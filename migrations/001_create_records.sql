BEGIN;

CREATE SCHEMA IF NOT EXISTS setline;

CREATE TABLE setline.records (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind SMALLINT NOT NULL CHECK (kind IN (1, 2, 3)),
    record_date DATE NOT NULL,
    recorded_at BIGINT NOT NULL,
    kilograms DOUBLE PRECISION,
    exercise VARCHAR(60),
    sets SMALLINT,
    reps SMALLINT,
    load DOUBLE PRECISION,
    meal SMALLINT,
    description VARCHAR(500)
);

CREATE UNIQUE INDEX records_weight_date_idx
    ON setline.records (record_date)
    WHERE kind = 1;

COMMIT;
