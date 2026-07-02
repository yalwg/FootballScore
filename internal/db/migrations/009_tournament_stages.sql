ALTER TABLE championships
    ADD COLUMN IF NOT EXISTS format TEXT NOT NULL DEFAULT 'league',
    ADD COLUMN IF NOT EXISTS ucl_spots INT NOT NULL DEFAULT 4,
    ADD COLUMN IF NOT EXISTS uel_spots INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS conference_spots INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS relegation_spots INT NOT NULL DEFAULT 3;

ALTER TABLE championship_results
    ADD COLUMN IF NOT EXISTS group_name TEXT;

ALTER TABLE matches
    ADD COLUMN IF NOT EXISTS stage TEXT NOT NULL DEFAULT 'league',
    ADD COLUMN IF NOT EXISTS round_number INT,
    ADD COLUMN IF NOT EXISTS group_name TEXT,
    ADD COLUMN IF NOT EXISTS playoff_round TEXT,
    ADD COLUMN IF NOT EXISTS bracket_slot INT;

CREATE INDEX IF NOT EXISTS idx_matches_champ_season_stage ON matches(championship_id, season, stage);
CREATE INDEX IF NOT EXISTS idx_championship_results_group ON championship_results(championship_id, season, group_name);

UPDATE championships SET format = 'league', ucl_spots = 4, uel_spots = 2, conference_spots = 1, relegation_spots = 3 WHERE id = 1;
UPDATE championships SET format = 'league', ucl_spots = 4, uel_spots = 2, conference_spots = 0, relegation_spots = 3 WHERE id IN (2, 3, 4, 6, 7);
UPDATE championships SET format = 'groups_playoff', ucl_spots = 0, uel_spots = 0, conference_spots = 0, relegation_spots = 0 WHERE id = 5;
UPDATE championships SET format = 'groups_playoff', ucl_spots = 0, uel_spots = 0, conference_spots = 0, relegation_spots = 0 WHERE id IN (8, 9);

UPDATE matches SET stage = 'league' WHERE stage IS NULL OR stage = '';
