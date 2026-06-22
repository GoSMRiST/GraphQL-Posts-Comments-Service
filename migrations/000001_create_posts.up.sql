CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    author_id INT NOT NULL,

    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,

    comments_enabled BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE INDEX idx_posts_created_at
    ON posts(created_at DESC);


CREATE INDEX idx_posts_author_id
    ON posts(author_id);