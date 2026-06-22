package memory_test

import (
	"Ozon/internal/core/comments"
	"Ozon/internal/repository/memory"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMemoryComment_CreateAndGetByID(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	c, err := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "hello"})

	require.NoError(t, err)
	require.Equal(t, 1, c.ID)
	require.Equal(t, "hello", c.Text)
	require.False(t, c.CreatedAt.IsZero(), "CreatedAt должен заполняться")

	got, err := repo.GetCommentByID(ctx, c.ID)
	require.NoError(t, err)
	require.Equal(t, c.ID, got.ID)
}

func TestMemoryComment_GetByID_NotFound(t *testing.T) {
	repo := memory.NewCommentRepository()

	_, err := repo.GetCommentByID(context.Background(), 999)

	require.ErrorIs(t, err, comments.ErrCommentNotFound)
}

func TestMemoryComment_IDs_AutoIncrement(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	c1, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "first"})
	c2, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "second"})

	require.Equal(t, 1, c1.ID)
	require.Equal(t, 2, c2.ID)
}

func TestMemoryComment_GetByPostID_Pagination(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "x"})
	}

	// Первая страница
	page1, err := repo.GetCommentsByPostID(ctx, 1, 3, 0)
	require.NoError(t, err)
	require.Len(t, page1, 3)

	// Вторая страница
	page2, err := repo.GetCommentsByPostID(ctx, 1, 3, 3)
	require.NoError(t, err)
	require.Len(t, page2, 2)

	// Offset за пределами — пустой результат
	page3, err := repo.GetCommentsByPostID(ctx, 1, 3, 10)
	require.NoError(t, err)
	require.Empty(t, page3)
}

func TestMemoryComment_GetByPostID_OnlyOwnPost(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "post1"})
	repo.CreateComment(ctx, &comments.Comment{PostID: 2, Text: "post2"})

	result, err := repo.GetCommentsByPostID(ctx, 1, 10, 0)

	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, 1, result[0].PostID)
}

func TestMemoryComment_GetByParentID(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	parent, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "parent"})

	reply1, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, ParentID: &parent.ID, Text: "reply1"})
	reply2, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, ParentID: &parent.ID, Text: "reply2"})

	result, err := repo.GetCommentsByParentID(ctx, parent.ID, 10, 0)

	require.NoError(t, err)
	require.Len(t, result, 2)
	require.Equal(t, reply1.ID, result[0].ID)
	require.Equal(t, reply2.ID, result[1].ID)
}

func TestMemoryComment_GetByParentID_Pagination(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	parent, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "parent"})

	for i := 0; i < 4; i++ {
		repo.CreateComment(ctx, &comments.Comment{PostID: 1, ParentID: &parent.ID, Text: "reply"})
	}

	page1, _ := repo.GetCommentsByParentID(ctx, parent.ID, 2, 0)
	page2, _ := repo.GetCommentsByParentID(ctx, parent.ID, 2, 2)

	require.Len(t, page1, 2)
	require.Len(t, page2, 2)

	// Все ID уникальны — страницы не пересекаются
	require.NotEqual(t, page1[0].ID, page2[0].ID)
}

func TestMemoryComment_GetByPostIDs(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "a"})
	repo.CreateComment(ctx, &comments.Comment{PostID: 2, Text: "b"})
	repo.CreateComment(ctx, &comments.Comment{PostID: 3, Text: "c"})

	result, err := repo.GetCommentsByPostIDs(ctx, []int{1, 2})

	require.NoError(t, err)
	require.Len(t, result, 2)

	postIDs := map[int]bool{}
	for _, c := range result {
		postIDs[c.PostID] = true
	}
	require.True(t, postIDs[1])
	require.True(t, postIDs[2])
	require.False(t, postIDs[3])
}

func TestMemoryComment_GetByIDs(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	c1, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "a"})
	c2, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "b"})
	repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "c"})

	result, err := repo.GetCommentsByIDs(ctx, []int{c1.ID, c2.ID})

	require.NoError(t, err)
	require.Len(t, result, 2)
}

func TestMemoryComment_GetByParentIDs(t *testing.T) {
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	p1, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "parent1"})
	p2, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "parent2"})

	repo.CreateComment(ctx, &comments.Comment{PostID: 1, ParentID: &p1.ID, Text: "child of p1"})
	repo.CreateComment(ctx, &comments.Comment{PostID: 1, ParentID: &p2.ID, Text: "child of p2"})

	result, err := repo.GetCommentsByParentIDs(ctx, []int{p1.ID, p2.ID})

	require.NoError(t, err)
	require.Len(t, result, 2)
}

func TestMemoryComment_HierarchyUnlimitedDepth(t *testing.T) {
	// Проверяем неограниченную вложенность комментариев
	repo := memory.NewCommentRepository()
	ctx := context.Background()

	prev, _ := repo.CreateComment(ctx, &comments.Comment{PostID: 1, Text: "level 0"})

	for i := 1; i <= 10; i++ {
		id := prev.ID
		prev, _ = repo.CreateComment(ctx, &comments.Comment{
			PostID:   1,
			ParentID: &id,
			Text:     "nested",
		})
		require.NotNil(t, prev)
	}

	// Проверяем, что последний уровень вложенности сохранён корректно
	got, err := repo.GetCommentByID(ctx, prev.ID)
	require.NoError(t, err)
	require.NotNil(t, got.ParentID)
}
