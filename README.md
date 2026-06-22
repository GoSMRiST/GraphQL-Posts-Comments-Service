## Запуск

### 1. Клонировать репозиторий

```bash
git clone <repo_url>
cd Ozon
```

### 2. Настроить `.env`

Пример:

```env
PORT=8080

STORAGE_TYPE=postgres
# memory | postgres

DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=ozon
```

Для запуска без PostgreSQL:

```env
STORAGE_TYPE=memory
```

---

### 3. Запустить проект

```bash
docker compose up --build
```

---

### 4. Запустить миграции (если используется PostgreSQL)

```bash
docker compose run migrator
```

---

## Доступ

GraphQL endpoint:

```text
http://localhost:8080/query
```

---

## Тестирование

Запуск тестов:

```bash
go test ./... -cover
```
