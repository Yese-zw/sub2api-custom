-- 请求溯源：定时从上游 provenance-access 接口同步的请求记录，用于把本地 usage_logs
-- 与上游实际承载请求的账号做比对（/key-usage「请求记录」与 GET /v1/usage/requests）。
-- source 是访问令牌的 sha256 前缀（不存令牌本身）；上游只保留近一段时间，按保留天数清理。
CREATE TABLE IF NOT EXISTS provenance_requests (
    upstream_id VARCHAR(64) PRIMARY KEY,
    source VARCHAR(32) NOT NULL DEFAULT '',
    request_id VARCHAR(128) NOT NULL DEFAULT '',
    at TIMESTAMPTZ NOT NULL,
    model VARCHAR(255) NOT NULL DEFAULT '',
    input_tokens BIGINT NOT NULL DEFAULT 0,
    output_tokens BIGINT NOT NULL DEFAULT 0,
    cache_write_tokens BIGINT NOT NULL DEFAULT 0,
    cache_read_tokens BIGINT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    account_label VARCHAR(255) NOT NULL DEFAULT '',
    masked_email VARCHAR(255) NOT NULL DEFAULT '',
    synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_provenance_requests_at
    ON provenance_requests (at);
CREATE INDEX IF NOT EXISTS idx_provenance_requests_request_id
    ON provenance_requests (request_id) WHERE request_id <> '';
CREATE INDEX IF NOT EXISTS idx_provenance_requests_fingerprint
    ON provenance_requests (input_tokens, output_tokens, cache_write_tokens, cache_read_tokens, at);

CREATE TABLE IF NOT EXISTS provenance_sync_state (
    source VARCHAR(32) PRIMARY KEY,
    watermark TIMESTAMPTZ,
    as_of TIMESTAMPTZ,
    available_from TIMESTAMPTZ,
    last_synced_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT ''
);
