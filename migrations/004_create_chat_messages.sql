BEGIN;

ALTER SCHEMA setline RENAME TO forma;

CREATE TABLE forma.chat_messages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role VARCHAR(20) NOT NULL CHECK (role IN ('user', 'assistant')),
    content TEXT NOT NULL,
    actions TEXT NOT NULL DEFAULT '[]',
    created_at BIGINT NOT NULL
);

COMMIT;
