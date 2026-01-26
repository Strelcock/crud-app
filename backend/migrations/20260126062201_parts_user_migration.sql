
-- +goose Up
-- +goose StatementBegin
ALTER TABLE parts ADD COLUMN user_id BIGINT NOT NULL DEFAULT 1;
ALTER TABLE parts ADD CONSTRAINT fk_parts_user 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE parts DROP CONSTRAINT fk_parts_user;
ALTER TABLE parts DROP COLUMN user_id;
-- +goose StatementEnd
