ALTER TABLE championships
    ADD COLUMN IF NOT EXISTS type TEXT NOT NULL DEFAULT 'national_clubs',
    ADD COLUMN IF NOT EXISTS logo_url TEXT;

ALTER TABLE teams
    ADD COLUMN IF NOT EXISTS logo_url TEXT,
    ADD COLUMN IF NOT EXISTS team_type TEXT NOT NULL DEFAULT 'club';

ALTER TABLE players
    ADD COLUMN IF NOT EXISTS photo_url TEXT,
    ADD COLUMN IF NOT EXISTS nationality TEXT NOT NULL DEFAULT 'Unknown',
    ADD COLUMN IF NOT EXISTS market_value BIGINT NOT NULL DEFAULT 0;

ALTER TABLE matches
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS second_half_started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS break_started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS is_on_break BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS current_half INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS frozen_minute INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS frozen_extra_minute INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS frozen_second INT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_team_subscriptions (
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    team_id INT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, team_id)
);

CREATE TABLE IF NOT EXISTS user_player_subscriptions (
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    player_id INT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, player_id)
);

CREATE TABLE IF NOT EXISTS team_squads (
    team_id INT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id INT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    season TEXT NOT NULL,
    PRIMARY KEY (team_id, player_id, season)
);

CREATE TABLE IF NOT EXISTS transfers (
    id SERIAL PRIMARY KEY,
    player_id INT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    from_team_id INT REFERENCES teams(id) ON DELETE SET NULL,
    to_team_id INT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    fee BIGINT NOT NULL DEFAULT 0,
    transfer_date DATE NOT NULL,
    season TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS match_events (
    id SERIAL PRIMARY KEY,
    match_id INT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    team_id INT NOT NULL REFERENCES teams(id),
    player_id INT REFERENCES players(id),
    related_player_id INT REFERENCES players(id),
    match_minute INT NOT NULL,
    extra_minute INT NOT NULL DEFAULT 0,
    match_second INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_match_events_match_id ON match_events(match_id);
CREATE INDEX IF NOT EXISTS idx_transfers_player_id ON transfers(player_id);
CREATE INDEX IF NOT EXISTS idx_team_squads_team_id ON team_squads(team_id);

UPDATE championships SET type = 'national_clubs' WHERE id IN (1, 2, 3, 4, 6, 7);
UPDATE championships SET type = 'international_clubs' WHERE id = 5;
