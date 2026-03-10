-- Migration: Add search_volume to keyword_groups table
ALTER TABLE keyword_groups 
ADD COLUMN IF NOT EXISTS search_volume INTEGER,
ADD COLUMN IF NOT EXISTS last_volume_check TIMESTAMP WITH TIME ZONE;
