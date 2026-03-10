-- Migration: Add initial search tracking columns to target_keywords
-- These columns were added after the initial table creation

-- Add new columns for initial search tracking
ALTER TABLE target_keywords 
    ADD COLUMN IF NOT EXISTS base_keyword_search_volume INTEGER DEFAULT 0,
    ADD COLUMN IF NOT EXISTS initial_search_count INTEGER DEFAULT 0,
    ADD COLUMN IF NOT EXISTS initial_search_completed INTEGER DEFAULT 0,
    ADD COLUMN IF NOT EXISTS initial_search_status VARCHAR(20) DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS initial_search_started_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS initial_search_completed_at TIMESTAMP WITH TIME ZONE;

-- Create index for initial search status
CREATE INDEX IF NOT EXISTS idx_target_keywords_initial_search_status ON target_keywords(initial_search_status);

-- Create table for initial search attempts if not exists
CREATE TABLE IF NOT EXISTS initial_search_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_keyword_id UUID REFERENCES target_keywords(id) ON DELETE CASCADE,
    search_engine VARCHAR(50) NOT NULL,
    attempt_number INTEGER NOT NULL,
    success BOOLEAN DEFAULT FALSE,
    position INTEGER,
    error_message TEXT,
    searched_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create index for initial search attempts
CREATE INDEX IF NOT EXISTS idx_initial_search_attempts_target_keyword_id ON initial_search_attempts(target_keyword_id);
