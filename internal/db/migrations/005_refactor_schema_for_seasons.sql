ALTER TABLE matches
    ADD COLUMN IF NOT EXISTS season TEXT,
    ADD COLUMN IF NOT EXISTS date DATE;

UPDATE matches m
SET
    season = COALESCE(m.season, c.season),
    date = COALESCE(m.date, m.match_time::date)
FROM championships c
WHERE c.id = m.championship_id;

UPDATE matches
SET
    season = COALESCE(season, 'unknown'),
    date = COALESCE(date, CURRENT_DATE);

ALTER TABLE matches
    ALTER COLUMN season SET NOT NULL,
    ALTER COLUMN date SET NOT NULL;

ALTER TABLE championship_results
    ADD COLUMN IF NOT EXISTS season TEXT;

UPDATE championship_results cr
SET season = c.season
FROM championships c
WHERE c.id = cr.championship_id
  AND cr.season IS NULL;

UPDATE championship_results
SET season = COALESCE(season, 'unknown');

ALTER TABLE championship_results
    ALTER COLUMN season SET NOT NULL;

DROP INDEX IF EXISTS idx_team_championships_championship;
DROP TABLE IF EXISTS team_championships;
DROP TABLE IF EXISTS player_season_stats;

ALTER TABLE championships
    DROP COLUMN IF EXISTS season;

ALTER TABLE teams
    DROP COLUMN IF EXISTS championship_id;

ALTER TABLE players
    DROP COLUMN IF EXISTS team_id;

ALTER TABLE matches
    DROP COLUMN IF EXISTS match_time;

ALTER TABLE championship_results DROP CONSTRAINT IF EXISTS championship_results_pkey;
ALTER TABLE championship_results
    ADD CONSTRAINT championship_results_pkey PRIMARY KEY (championship_id, season, team_id);
