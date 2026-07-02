ALTER TABLE teams
    ADD COLUMN IF NOT EXISTS coach_name TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS match_lineups (
    match_id INT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    team_id INT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id INT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('starter', 'bench')),
    lineup_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (match_id, player_id)
);

CREATE INDEX IF NOT EXISTS idx_match_lineups_match_team ON match_lineups(match_id, team_id);

UPDATE teams SET coach_name = CASE
    WHEN name = 'Manchester City' THEN 'Pep Guardiola'
    WHEN name = 'Liverpool' THEN 'Arne Slot'
    WHEN name = 'Argentina' THEN 'Lionel Scaloni'
    WHEN name = 'Ukraine' THEN 'Serhiy Rebrov'
    WHEN name = 'England' THEN 'Thomas Tuchel'
    WHEN name = 'France' THEN 'Didier Deschamps'
    WHEN name = 'Spain' THEN 'Luis de la Fuente'
    WHEN name = 'Germany' THEN 'Julian Nagelsmann'
    ELSE coach_name
END
WHERE coach_name = '';

UPDATE championships SET country = CASE
    WHEN name ILIKE '%Premier League%' THEN 'England'
    WHEN name ILIKE '%La Liga%' THEN 'Spain'
    WHEN name ILIKE '%Bundesliga%' THEN 'Germany'
    WHEN name ILIKE '%Serie A%' THEN 'Italy'
    WHEN name ILIKE '%Ligue 1%' THEN 'France'
    ELSE country
END
WHERE COALESCE(country, '') = '';

DELETE FROM transfers tr
USING teams ft, teams tt
WHERE tr.from_team_id = ft.id
  AND tr.to_team_id = tt.id
  AND ft.team_type <> tt.team_type;

WITH ranked AS (
    SELECT ctid,
           ROW_NUMBER() OVER (
               PARTITION BY player_id, season
               ORDER BY COALESCE(lineup_order, 999), team_id
           ) AS rn
    FROM team_squads
)
DELETE FROM team_squads ts
USING ranked r
WHERE ts.ctid = r.ctid
  AND r.rn > 1;
