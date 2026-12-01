BEGIN;

ALTER TABLE setline.records RENAME COLUMN sets TO set_count;
ALTER TABLE setline.records RENAME COLUMN reps TO repetitions_per_set;
ALTER TABLE setline.records RENAME COLUMN load TO load_kilograms;

COMMIT;
