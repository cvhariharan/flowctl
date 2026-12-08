ALTER TABLE api_tokens DROP COLUMN IF EXISTS access;

DROP TYPE IF EXISTS api_token_access;
