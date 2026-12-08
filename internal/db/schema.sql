CREATE TABLE IF NOT EXISTS users (
                                     id UUID PRIMARY KEY,
                                     email TEXT NOT NULL UNIQUE,
                                     password_hash TEXT NOT NULL,
                                     display_name TEXT NOT NULL,
                                     beacon_token TEXT NOT NULL UNIQUE,
                                     is_admin BOOLEAN NOT NULL DEFAULT FALSE,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS connection_types (
                                                id UUID PRIMARY KEY,
                                                name TEXT NOT NULL UNIQUE,
                                                description TEXT NOT NULL DEFAULT '',
                                                created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE connection_types ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS connections (
                                           id UUID PRIMARY KEY,
                                           user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                           connected_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                           connection_type_id UUID NOT NULL REFERENCES connection_types(id) ON DELETE RESTRICT,
                                           created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                           UNIQUE(user_id, connected_user_id),
                                           CHECK(user_id <> connected_user_id)
);

CREATE TABLE IF NOT EXISTS friend_requests (
                                               id UUID PRIMARY KEY,
                                               sender_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                               recipient_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                               sender_connection_type_id UUID NOT NULL REFERENCES connection_types(id) ON DELETE RESTRICT,
                                               recipient_connection_type_id UUID REFERENCES connection_types(id) ON DELETE RESTRICT,
                                               status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'rejected')),
                                               created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                               responded_at TIMESTAMPTZ,
                                               CHECK (sender_id <> recipient_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_friend_requests_pending_pair
    ON friend_requests (sender_id, recipient_id) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_friend_requests_recipient_status
    ON friend_requests (recipient_id, status);

CREATE TABLE IF NOT EXISTS groups_table (
                                            id UUID PRIMARY KEY,
                                            owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                            name TEXT NOT NULL,
                                            created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS group_members (
                                             group_id UUID NOT NULL REFERENCES groups_table(id) ON DELETE CASCADE,
                                             user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                             joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                             PRIMARY KEY(group_id, user_id)
);

CREATE TABLE IF NOT EXISTS time_sessions (
                                             id UUID PRIMARY KEY,
                                             user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                             started_at TIMESTAMPTZ NOT NULL,
                                             ended_at TIMESTAMPTZ NOT NULL,
                                             source TEXT NOT NULL DEFAULT 'bluetooth',
                                             CHECK(ended_at > started_at)
);

CREATE TABLE IF NOT EXISTS session_participants (
                                                    session_id UUID NOT NULL REFERENCES time_sessions(id) ON DELETE CASCADE,
                                                    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                                    PRIMARY KEY(session_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_connections_user ON connections(user_id);
CREATE INDEX IF NOT EXISTS idx_connections_connected_user ON connections(connected_user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON time_sessions(user_id, started_at);
CREATE INDEX IF NOT EXISTS idx_session_participants_user ON session_participants(user_id);

INSERT INTO connection_types(id, name, description)
VALUES
    ('00000000-0000-4000-8000-000000000001', 'Family', 'Family members and relatives'),
    ('00000000-0000-4000-8000-000000000002', 'Friends', 'Friends and people I socialise with'),
    ('00000000-0000-4000-8000-000000000003', 'Colleagues', 'People I work or study with')
ON CONFLICT (name) DO NOTHING;


-- Group features used by the Android client.
CREATE TABLE IF NOT EXISTS group_nicknames (
                                               group_id UUID NOT NULL REFERENCES groups_table(id) ON DELETE CASCADE,
                                               user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                               nickname TEXT,
                                               PRIMARY KEY(group_id, user_id)
);

CREATE TABLE IF NOT EXISTS group_activities (
                                                id UUID PRIMARY KEY,
                                                group_id UUID NOT NULL REFERENCES groups_table(id) ON DELETE CASCADE,
                                                name TEXT NOT NULL,
                                                description TEXT NOT NULL DEFAULT '',
                                                created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS group_availability (
                                                  id UUID PRIMARY KEY,
                                                  activity_id UUID NOT NULL REFERENCES group_activities(id) ON DELETE CASCADE,
                                                  member_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                                  date DATE NOT NULL,
                                                  start_time TIME NOT NULL,
                                                  end_time TIME NOT NULL,
                                                  note TEXT NOT NULL DEFAULT '',
                                                  CHECK (end_time > start_time)
);
CREATE INDEX IF NOT EXISTS idx_group_activities_group ON group_activities(group_id);
CREATE INDEX IF NOT EXISTS idx_group_availability_activity_date ON group_availability(activity_id,date);


-- Hashed, rotating refresh tokens. Raw tokens are never stored in the database.
CREATE TABLE IF NOT EXISTS refresh_tokens (
                                              id BIGSERIAL PRIMARY KEY,
                                              user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                              token_hash TEXT NOT NULL UNIQUE,
                                              expires_at TIMESTAMPTZ NOT NULL,
                                              created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                                              revoked_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
