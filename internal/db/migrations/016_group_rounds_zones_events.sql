ALTER TABLE championship_zone_rules
    ADD COLUMN IF NOT EXISTS positions TEXT NOT NULL DEFAULT '';

UPDATE matches
SET round_number = 1
WHERE stage IN ('group', 'league') AND round_number IS NULL;

CREATE INDEX IF NOT EXISTS idx_matches_round_home_team
    ON matches (championship_id, season, stage, round_number, home_team_id)
    WHERE stage IN ('group', 'league') AND home_team_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_matches_round_away_team
    ON matches (championship_id, season, stage, round_number, away_team_id)
    WHERE stage IN ('group', 'league') AND away_team_id IS NOT NULL;

ALTER TABLE players
    ADD COLUMN IF NOT EXISTS birth_date DATE;

ALTER TABLE team_squads
    ADD COLUMN IF NOT EXISTS shirt_number INT;
