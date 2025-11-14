DROP TRIGGER IF EXISTS set_prs_updated_at ON pull_requests;
DROP TRIGGER IF EXISTS set_users_updated_at ON users;
DROP FUNCTION IF EXISTS set_updated_at;

DROP INDEX IF EXISTS idx_pr_reviewers_pr;
DROP INDEX IF EXISTS idx_pr_reviewers_reviewer;
DROP INDEX IF EXISTS idx_prs_author;
DROP INDEX IF EXISTS idx_prs_status;
DROP INDEX IF EXISTS idx_users_team_active;

ALTER TABLE pr_reviewers DROP CONSTRAINT IF EXISTS pr_max_two_reviewers_per_pr;

DROP TABLE IF EXISTS pr_reviewers;
DROP TABLE IF EXISTS pull_requests;
DROP TYPE IF EXISTS pr_status;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS teams;
