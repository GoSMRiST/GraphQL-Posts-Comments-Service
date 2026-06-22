CREATE TABLE IF NOT EXISTS comments (
    id SERIAL PRIMARY KEY,

    post_id INT NOT NULL,
    parent_id INT NULL,

    text VARCHAR(2000) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_comments_post
    FOREIGN KEY (post_id)
    REFERENCES posts(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_comments_parent
    FOREIGN KEY (parent_id)
    REFERENCES comments(id)
    ON DELETE CASCADE
);


CREATE INDEX idx_comments_post_created_at
    ON comments(post_id, created_at);


CREATE INDEX idx_comments_parent_id
    ON comments(parent_id);