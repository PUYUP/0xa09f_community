-- +goose Up

-- Members' emails are needed to list workshop members and match invitations.
-- Synced from the JWT `email` claim on every authenticated request.
ALTER TABLE profiles ADD COLUMN email TEXT NOT NULL DEFAULT '';
CREATE INDEX profiles_email_idx ON profiles (email);

CREATE TABLE workshops (
    id          BIGSERIAL PRIMARY KEY,
    slug        TEXT NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 60),
    name        TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    description TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 2000),
    -- private: members only | members: any signed-in a09f member | public: anyone
    visibility  TEXT NOT NULL DEFAULT 'private' CHECK (visibility IN ('private', 'members', 'public')),
    created_by  BIGINT NOT NULL REFERENCES profiles (user_id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Roles, highest first: owner > admin > member > viewer.
-- The rules about who may do what live in internal/workshop/policy.go.
CREATE TABLE workshop_members (
    workshop_id BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    user_id     BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    role        TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'member', 'viewer')),
    invited_by  BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    joined_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (workshop_id, user_id)
);
-- Exactly one owner per workshop (ownership moves with an explicit transfer).
CREATE UNIQUE INDEX workshop_members_one_owner ON workshop_members (workshop_id) WHERE role = 'owner';
CREATE INDEX workshop_members_user_idx ON workshop_members (user_id);

-- Invitations are addressed to an email and can only be accepted by a member
-- signed in with that email, so a forwarded link is useless to anyone else.
CREATE TABLE workshop_invitations (
    id           BIGSERIAL PRIMARY KEY,
    workshop_id  BIGINT NOT NULL REFERENCES workshops (id) ON DELETE CASCADE,
    email        TEXT NOT NULL CHECK (email = lower(email)),
    role         TEXT NOT NULL CHECK (role IN ('admin', 'member', 'viewer')),
    invited_by   BIGINT NOT NULL REFERENCES profiles (user_id) ON DELETE CASCADE,
    status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined', 'revoked')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL DEFAULT now() + INTERVAL '14 days',
    responded_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX workshop_invitations_one_pending ON workshop_invitations (workshop_id, email) WHERE status = 'pending';
CREATE INDEX workshop_invitations_email_idx ON workshop_invitations (email) WHERE status = 'pending';

-- +goose Down
DROP TABLE workshop_invitations;
DROP TABLE workshop_members;
DROP TABLE workshops;
DROP INDEX profiles_email_idx;
ALTER TABLE profiles DROP COLUMN email;
