// Package server — композиционный корень приложения. Здесь, и только здесь,
// конкретные реализации (Postgres- или memory-репозитории, сервисы, broker,
// GraphQL resolver) собираются вместе и связываются с HTTP-сервером.
// cmd/app/main.go остаётся тонким: только инициализация конфига/логгера и
// вызов server.New + Run.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"Ozon/internal/config"
	"Ozon/internal/core/comments"
	"Ozon/internal/core/posts"
	"Ozon/internal/pubsub"
	"Ozon/internal/repository"
	"Ozon/internal/repository/memory"
	"Ozon/internal/service"
	"Ozon/internal/transport/graphql"
	"Ozon/internal/transport/graphql/graph"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Server владеет HTTP-сервером и (опционально) пулом соединений с Postgres,
// и отвечает за их согласованный запуск/остановку.
type Server struct {
	log    *slog.Logger
	cfg    *config.Config
	http   *http.Server
	pgPool *pgxpool.Pool // nil при STORAGE_TYPE=memory
}

// New собирает все зависимости согласно cfg.StorageType и возвращает Server,
// готовый к запуску через Run. Соединение с Postgres (если выбрано)
// устанавливается и проверяется (Ping) здесь же — чтобы упасть сразу при
// старте, а не при первом GraphQL-запросе.
func New(ctx context.Context, cfg *config.Config, log *slog.Logger) (*Server, error) {
	var (
		postRepo    posts.Repository
		commentRepo comments.Repository
		pgPool      *pgxpool.Pool
	)

	switch cfg.StorageType {
	case config.StoragePostgres:
		pool, err := newPostgresPool(ctx, cfg)
		if err != nil {
			return nil, fmt.Errorf("server: postgres connect: %w", err)
		}

		pgPool = pool
		postRepo = repository.NewPostRepo(pool)
		commentRepo = repository.NewCommentRepository(pool)

		log.Info("storage initialized", "type", config.StoragePostgres, "host", cfg.DBHost, "db", cfg.DBName)

	case config.StorageMemory:
		memPosts := memory.NewPostRepository()
		seedMemoryStorage(memPosts)

		postRepo = memPosts
		commentRepo = memory.NewCommentRepository()

		log.Info("storage initialized", "type", config.StorageMemory)

	default:
		// Сюда не должны попасть — config.validate() уже проверяет значение,
		// но проверяем ещё раз на случай прямого вызова New с самодельным cfg.
		return nil, fmt.Errorf("server: unknown storage type %q", cfg.StorageType)
	}

	postService := service.NewPostService(log, postRepo)
	broker := pubsub.NewCommentBroker()
	commentService := service.NewCommentService(log, commentRepo, postRepo, broker)

	resolver := graph.NewResolver(postService, commentService, broker)

	mux := http.NewServeMux()
	mux.Handle("/", graphql.PlaygroundHandler("/query"))
	mux.Handle("/query", graph.LoaderMiddleware(commentService)(graphql.NewHandler(resolver)))

	httpServer := &http.Server{
		Addr:         cfg.HostAddress,
		Handler:      mux,
		ReadTimeout:  cfg.ServTimeout,
		WriteTimeout: cfg.ServTimeout,
	}

	return &Server{
		log:    log,
		cfg:    cfg,
		http:   httpServer,
		pgPool: pgPool,
	}, nil
}

// Run запускает HTTP-сервер и блокируется до отмены ctx или получения
// SIGINT/SIGTERM, после чего выполняет graceful shutdown.
func (s *Server) Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)

	go func() {
		s.log.Info("http server started", "addr", s.cfg.HostAddress)

		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}

		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		s.log.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("server: listen: %w", err)
		}
	}

	return s.shutdown()
}

// shutdown останавливает HTTP-сервер (дожидаясь активных запросов в пределах
// cfg.ServTimeout) и закрывает пул соединений с Postgres, если он был открыт.
func (s *Server) shutdown() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ServTimeout)
	defer cancel()

	if err := s.http.Shutdown(shutdownCtx); err != nil {
		s.log.Error("http server graceful shutdown failed, forcing close", "error", err)
		_ = s.http.Close()
	}

	if s.pgPool != nil {
		s.pgPool.Close()
	}

	s.log.Info("server stopped")

	return nil
}

// newPostgresPool создаёт пул соединений pgx и сразу проверяет его пингом —
// чтобы сервис падал на старте, если БД недоступна, а не в рантайме.
func newPostgresPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ServTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}

// seedMemoryStorage наполняет in-memory хранилище парой демо-постов.
//
// Временное решение: в API пока нет мутации createPost, поэтому без
// сидирования STORAGE_TYPE=memory стартовал бы с пустым списком постов и его
// было бы нечем проверить вручную через Playground. Удалить этот вызов, как
// только появится createPost.
func seedMemoryStorage(repo *memory.PostRepository) {
	repo.Seed(&posts.Post{
		AuthorID:        1,
		Title:           "Добро пожаловать",
		Content:         "Демонстрационный пост в in-memory хранилище (STORAGE_TYPE=memory).",
		CommentsEnabled: true,
	})

	repo.Seed(&posts.Post{
		AuthorID:        1,
		Title:           "Комментарии отключены",
		Content:         "На этом посте комментирование запрещено — для проверки ErrCommentsDisabled.",
		CommentsEnabled: false,
	})
}
