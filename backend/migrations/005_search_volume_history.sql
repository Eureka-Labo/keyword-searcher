-- Migration: Create search volume history table for trend tracking
CREATE TABLE IF NOT EXISTS search_volume_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    base_keyword TEXT NOT NULL,
    search_volume INTEGER NOT NULL,
    monthly_searches INTEGER,
    competition FLOAT,
    cpc FLOAT,
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    source VARCHAR(50) DEFAULT 'google_ads' -- 'google_ads', 'api', 'manual'
);

-- Index for quick lookups
CREATE INDEX IF NOT EXISTS idx_volume_history_keyword ON search_volume_history(base_keyword);
CREATE INDEX IF NOT EXISTS idx_volume_history_recorded ON search_volume_history(recorded_at);
CREATE INDEX IF NOT EXISTS idx_volume_history_keyword_date ON search_volume_history(base_keyword, recorded_at);

-- Add search_volume and last_volume_check to keyword_groups table
ALTER TABLE keyword_groups 
ADD COLUMN IF NOT EXISTS search_volume INTEGER,
ADD COLUMN IF NOT EXISTS last_volume_check TIMESTAMP WITH TIME ZONE;
