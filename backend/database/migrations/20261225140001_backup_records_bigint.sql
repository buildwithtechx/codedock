-- +goose Up
ALTER TABLE backup_records
    ALTER COLUMN file_size_bytes TYPE bigint,
    ALTER COLUMN protected_until TYPE bigint;

-- +goose Down
ALTER TABLE backup_records
    ALTER COLUMN file_size_bytes TYPE integer,
    ALTER COLUMN protected_until TYPE integer;
