ALTER TABLE teams ADD COLUMN IF NOT EXISTS country TEXT NOT NULL DEFAULT '';
ALTER TABLE championships ADD COLUMN IF NOT EXISTS country TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS championship_seasons (
    championship_id INT NOT NULL REFERENCES championships(id) ON DELETE CASCADE,
    season TEXT NOT NULL,
    PRIMARY KEY (championship_id, season)
);

CREATE TABLE IF NOT EXISTS championship_groups (
    championship_id INT NOT NULL REFERENCES championships(id) ON DELETE CASCADE,
    season TEXT NOT NULL,
    group_name TEXT NOT NULL,
    PRIMARY KEY (championship_id, season, group_name)
);

CREATE TABLE IF NOT EXISTS championship_zone_rules (
    id SERIAL PRIMARY KEY,
    championship_id INT NOT NULL REFERENCES championships(id) ON DELETE CASCADE,
    season TEXT NOT NULL,
    name TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '#3b82f6',
    start_pos INT NOT NULL,
    end_pos INT NOT NULL
);

INSERT INTO championship_seasons (championship_id, season)
SELECT DISTINCT championship_id, season FROM championship_results
ON CONFLICT DO NOTHING;

INSERT INTO championship_seasons (championship_id, season)
SELECT DISTINCT championship_id, season FROM matches
ON CONFLICT DO NOTHING;

INSERT INTO championship_groups (championship_id, season, group_name)
SELECT DISTINCT championship_id, season, group_name
FROM championship_results
WHERE group_name IS NOT NULL AND group_name <> ''
ON CONFLICT DO NOTHING;

UPDATE championships SET country = CASE
    WHEN id = 1 THEN 'England'
    WHEN id = 2 THEN 'Spain'
    WHEN id = 3 THEN 'Germany'
    WHEN id = 4 THEN 'Italy'
    WHEN id = 6 THEN 'France'
    WHEN id = 7 THEN 'Netherlands'
    ELSE country
END;

UPDATE teams SET country = CASE
    WHEN team_type = 'national' THEN name
    WHEN id IN (1,2,3,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37) THEN 'England'
    WHEN id IN (4,5,38,41) THEN 'Spain'
    WHEN id IN (9,10,40) THEN 'Germany'
    WHEN id IN (6,39,42) THEN 'Italy'
    WHEN id IN (7) THEN 'France'
    WHEN id IN (8) THEN 'Netherlands'
    ELSE country
END
WHERE country = '';

INSERT INTO championship_zone_rules (championship_id, season, name, color, start_pos, end_pos)
VALUES
    (1, '2025/2026', 'Лига чемпионов', '#2563eb', 1, 4),
    (1, '2025/2026', 'Лига Европы', '#ea580c', 5, 6),
    (1, '2025/2026', 'Лига конференций', '#7c3aed', 7, 7),
    (1, '2025/2026', 'Вылет', '#dc2626', 18, 20)
ON CONFLICT DO NOTHING;
