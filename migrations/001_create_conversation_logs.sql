-- Conversation Logs Table
CREATE TABLE IF NOT EXISTS conversation_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    api_key_id BIGINT NOT NULL REFERENCES api_keys(id) ON DELETE CASCADE,
    request_id VARCHAR(64) NOT NULL,
    model VARCHAR(100) NOT NULL,
    platform VARCHAR(50) NOT NULL DEFAULT 'openai',
    role VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    input_tokens INTEGER DEFAULT 0,
    output_tokens INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_conversation_logs_user_id ON conversation_logs(user_id);
CREATE INDEX idx_conversation_logs_api_key_id ON conversation_logs(api_key_id);
CREATE INDEX idx_conversation_logs_request_id ON conversation_logs(request_id);
CREATE INDEX idx_conversation_logs_created_at ON conversation_logs(created_at);
CREATE INDEX idx_conversation_logs_user_created ON conversation_logs(user_id, created_at DESC);
