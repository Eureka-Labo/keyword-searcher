-- Allow search_tracking and search_attempts to track group base keywords (without variations)
ALTER TABLE search_tracking ALTER COLUMN variation_id DROP NOT NULL;
ALTER TABLE search_tracking ADD COLUMN IF NOT EXISTS group_id UUID REFERENCES keyword_groups(id);
ALTER TABLE search_tracking ADD COLUMN IF NOT EXISTS keyword TEXT;
CREATE INDEX IF NOT EXISTS idx_search_tracking_group_id ON search_tracking(group_id);

ALTER TABLE search_attempts ALTER COLUMN variation_id DROP NOT NULL;
ALTER TABLE search_attempts ADD COLUMN IF NOT EXISTS group_id UUID REFERENCES keyword_groups(id);
ALTER TABLE search_attempts ADD COLUMN IF NOT EXISTS keyword TEXT;
