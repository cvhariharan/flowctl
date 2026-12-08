CREATE TYPE api_token_access AS ENUM (
    'read_only',
    'read_write'
);

ALTER TABLE api_tokens ADD COLUMN IF NOT EXISTS access api_token_access NOT NULL DEFAULT 'read_write';
