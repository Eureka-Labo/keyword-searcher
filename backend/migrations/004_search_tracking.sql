-- Migration: Add search tracking tables
-- Track how many times we've searched each keyword
CREATE TABLE IF NOT EXISTS search_tracking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    variation_id UUID REFERENCES keyword_variations(id),
    search_count INTEGER DEFAULT 0,
    last_searched_at TIMESTAMP WITH TIME ZONE,
    next_search_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    daily_search_count INTEGER DEFAULT 0,
    monthly_search_count INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(variation_id)
);

-- Track search sessions/batches
CREATE TABLE IF NOT EXISTS search_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_type VARCHAR(50) NOT NULL, -- 'daily', 'manual', 'scheduled'
    started_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    total_keywords INTEGER DEFAULT 0,
    processed_keywords INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'running', -- 'running', 'completed', 'failed', 'paused'
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Track individual search attempts
CREATE TABLE IF NOT EXISTS search_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES search_sessions(id),
    variation_id UUID REFERENCES keyword_variations(id),
    search_engine VARCHAR(50) NOT NULL,
    attempted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    success BOOLEAN DEFAULT FALSE,
    error_message TEXT,
    results_count INTEGER DEFAULT 0
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_search_tracking_variation ON search_tracking(variation_id);
CREATE INDEX IF NOT EXISTS idx_search_tracking_next_search ON search_tracking(next_search_at);
CREATE INDEX IF NOT EXISTS idx_search_sessions_status ON search_sessions(status);
CREATE INDEX IF NOT EXISTS idx_search_attempts_session ON search_attempts(session_id);
