-- +goose Up
-- Expand only: nullable, so old readers/writers remain compatible.
ALTER TABLE course_devices ADD COLUMN display_label text;
-- +goose Down
ALTER TABLE course_devices DROP COLUMN display_label;
