-- Migration: Create target_keywords table with initial search tracking
-- Target keywords track specific keyword phrases derived from base keywords

CREATE TABLE IF NOT EXISTS target_keywords (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID REFERENCES keyword_groups(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id),
    base_keyword TEXT NOT NULL,
    target_phrase TEXT NOT NULL,
    combined_keyword TEXT NOT NULL,
    search_engines TEXT[] NOT NULL,
    target_position INTEGER DEFAULT 1,
    search_volume INTEGER DEFAULT 0,
    base_keyword_search_volume INTEGER DEFAULT 0, -- Search volume of the base keyword
    is_subscribed BOOLEAN DEFAULT FALSE,
    subscription_end TIMESTAMP WITH TIME ZONE,
    daily_check_count INTEGER DEFAULT 1,
    last_checked_at TIMESTAMP WITH TIME ZONE,
    current_rank INTEGER,
    appeared_in_autocomplete BOOLEAN DEFAULT FALSE,
    last_autocomplete_check TIMESTAMP WITH TIME ZONE,
    -- Initial search tracking fields
    initial_search_count INTEGER DEFAULT 0, -- Total searches needed after registration
    initial_search_completed INTEGER DEFAULT 0, -- How many completed
    initial_search_status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'in_progress', 'completed'
    initial_search_started_at TIMESTAMP WITH TIME ZONE,
    initial_search_completed_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Table for rank history of target keywords
CREATE TABLE IF NOT EXISTS target_keyword_ranks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_keyword_id UUID REFERENCES target_keywords(id) ON DELETE CASCADE,
    search_engine VARCHAR(50) NOT NULL,
    position INTEGER NOT NULL,
    page_title TEXT,
    page_url TEXT,
    checked_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Table for autocomplete check history
CREATE TABLE IF NOT EXISTS target_keyword_autocomplete (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_keyword_id UUID REFERENCES target_keywords(id) ON DELETE CASCADE,
    search_engine VARCHAR(50) NOT NULL,
    base_keyword TEXT NOT NULL,
    combined_keyword TEXT NOT NULL,
    appeared_in_suggestions BOOLEAN DEFAULT FALSE,
    suggestion_position INTEGER,
    all_suggestions TEXT[],
    screenshot_path TEXT,
    checked_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Table for initial search attempts (tracks each individual search during initial phase)
CREATE TABLE IF NOT EXISTS initial_search_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_keyword_id UUID REFERENCES target_keywords(id) ON DELETE CASCADE,
    search_engine VARCHAR(50) NOT NULL,
    attempt_number INTEGER NOT NULL, -- Which attempt (1, 2, 3, ...)
    success BOOLEAN DEFAULT FALSE,
    position INTEGER, -- Rank found in this search
    error_message TEXT,
    searched_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_target_keywords_group_id ON target_keywords(group_id);
CREATE INDEX IF NOT EXISTS idx_target_keywords_user_id ON target_keywords(user_id);
CREATE INDEX IF NOT EXISTS idx_target_keywords_is_active ON target_keywords(is_active);
CREATE INDEX IF NOT EXISTS idx_target_keywords_is_subscribed ON target_keywords(is_subscribed);
CREATE INDEX IF NOT EXISTS idx_target_keywords_initial_search_status ON target_keywords(initial_search_status);
CREATE INDEX IF NOT EXISTS idx_target_keyword_ranks_target_keyword_id ON target_keyword_ranks(target_keyword_id);
CREATE INDEX IF NOT EXISTS idx_target_keyword_ranks_checked_at ON target_keyword_ranks(checked_at);
CREATE INDEX IF NOT EXISTS idx_target_keyword_autocomplete_target_keyword_id ON target_keyword_autocomplete(target_keyword_id);
CREATE INDEX IF NOT EXISTS idx_initial_search_attempts_target_keyword_id ON initial_search_attempts(target_keyword_id);
