BEGIN;

CREATE TABLE forma.memories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category SMALLINT NOT NULL CHECK (category IN (1, 2, 3, 4, 5)),
    content TEXT NOT NULL,
    updated_at BIGINT NOT NULL
);

COMMIT;
