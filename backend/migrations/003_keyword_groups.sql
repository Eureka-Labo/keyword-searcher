-- Migration: Create keyword_groups table for base + additional keywords
CREATE TABLE IF NOT EXISTS keyword_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    base_keyword TEXT NOT NULL,
    search_engines TEXT[] NOT NULL,
    target_position INTEGER DEFAULT 1,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Table for additional keywords that combine with base
CREATE TABLE IF NOT EXISTS keyword_variations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID REFERENCES keyword_groups(id) ON DELETE CASCADE,
    additional_keyword TEXT NOT NULL,
    combined_keyword TEXT NOT NULL, -- base + additional
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Update rankings table to reference variations instead
-- Note: We'll keep existing rankings table but add variation_id
ALTER TABLE rankings ADD COLUMN IF NOT EXISTS variation_id UUID REFERENCES keyword_variations(id);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_keyword_groups_user_id ON keyword_groups(user_id);
CREATE INDEX IF NOT EXISTS idx_keyword_groups_is_active ON keyword_groups(is_active);
CREATE INDEX IF NOT EXISTS idx_keyword_variations_group_id ON keyword_variations(group_id);
CREATE INDEX IF NOT EXISTS idx_keyword_variations_is_active ON keyword_variations(is_active);
CREATE INDEX IF NOT EXISTS idx_rankings_variation_id ON rankings(variation_id);
