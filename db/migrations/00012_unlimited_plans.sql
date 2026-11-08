-- Plans grant creation rights without commercial usage quotas during the pilot.
-- Deploy the API that no longer reads max_teams before applying this migration.
ALTER TABLE plans DROP COLUMN max_teams;
