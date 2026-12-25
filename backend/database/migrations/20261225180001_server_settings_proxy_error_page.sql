-- +goose Up
ALTER TABLE server_settings
    ADD COLUMN IF NOT EXISTS proxy_error_page TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE server_settings
    DROP COLUMN IF EXISTS proxy_error_page;
