-- Enable UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Teams
CREATE TABLE teams (
    id          uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        text NOT NULL UNIQUE,
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- Users
CREATE TABLE users (
    id          uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        text NOT NULL UNIQUE,
    is_active   boolean NOT NULL DEFAULT true,
    team_id     uuid NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Pull Requests
CREATE TYPE pr_status AS ENUM ('OPEN','MERGED');

CREATE TABLE pull_requests (
    id                   uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    title                text NOT NULL,
    author_id            uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status               pr_status NOT NULL DEFAULT 'OPEN',
    need_more_reviewers  boolean NOT NULL DEFAULT false,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

-- PR Reviewers (join table)
CREATE TABLE pr_reviewers (
    id           uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    pr_id        uuid NOT NULL REFERENCES pull_requests(id) ON DELETE CASCADE,
    reviewer_id  uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (pr_id, reviewer_id)
);

-- Enforce <= 2 reviewers per PR via trigger (CHECK с подзапросом в Postgres запрещён)
CREATE OR REPLACE FUNCTION pr_enforce_max_two_reviewers()
RETURNS trigger AS $$
DECLARE
    cnt integer;
BEGIN
  SELECT COUNT(*) INTO cnt FROM pr_reviewers r WHERE r.pr_id = NEW.pr_id;
  IF TG_OP = 'INSERT' THEN
    IF cnt >= 2 THEN
      RAISE EXCEPTION 'PR % already has % reviewers (max 2)', NEW.pr_id, cnt;
    END IF;
  ELSIF TG_OP = 'UPDATE' THEN
    -- если меняется pr_id или reviewer_id, перепроверим лимит
    IF NEW.pr_id <> OLD.pr_id THEN
      IF cnt >= 2 THEN
        RAISE EXCEPTION 'PR % already has % reviewers (max 2)', NEW.pr_id, cnt;
      END IF;
    END IF;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER pr_reviewers_max2_ins
BEFORE INSERT ON pr_reviewers
FOR EACH ROW EXECUTE FUNCTION pr_enforce_max_two_reviewers();

CREATE TRIGGER pr_reviewers_max2_upd
BEFORE UPDATE OF pr_id, reviewer_id ON pr_reviewers
FOR EACH ROW EXECUTE FUNCTION pr_enforce_max_two_reviewers();

-- Helpful indexes
CREATE INDEX idx_users_team_active ON users(team_id, is_active);
CREATE INDEX idx_prs_status ON pull_requests(status);
CREATE INDEX idx_prs_author ON pull_requests(author_id);
CREATE INDEX idx_pr_reviewers_reviewer ON pr_reviewers(reviewer_id);
CREATE INDEX idx_pr_reviewers_pr ON pr_reviewers(pr_id);

-- Updated_at triggers
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_prs_updated_at
BEFORE UPDATE ON pull_requests
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
