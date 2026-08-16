CREATE INDEX IF NOT EXISTS idx_equipmentItems_household_status ON equipmentItems(household_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_equipmentItems_creator ON equipmentItems(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_equipmentItems_tags ON equipmentItems USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_equipmentItem_time ON comments(equipmentItem_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_household_time ON audit_events(household_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
