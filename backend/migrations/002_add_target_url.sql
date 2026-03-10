-- Migration: Add target_url to keywords table
ALTER TABLE keywords ADD COLUMN IF NOT EXISTS target_url TEXT;
