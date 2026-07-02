ALTER TABLE matches
    ALTER COLUMN home_team_id DROP NOT NULL,
    ALTER COLUMN away_team_id DROP NOT NULL;

-- More visible seasons for domestic leagues.
INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
SELECT c.championship_id, s.season, c.team_id, 0, 0, NULL
FROM (
    SELECT DISTINCT championship_id, team_id
    FROM championship_results
    WHERE championship_id IN (1, 2, 3, 4, 6, 7)
      AND (group_name IS NULL OR group_name = '')
) c
CROSS JOIN (VALUES ('2023/2024'), ('2026/2027')) AS s(season)
ON CONFLICT DO NOTHING;

-- More visible seasons for cup-style tournaments.
INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
SELECT c.championship_id, s.season, c.team_id, 0, 0, c.group_name
FROM (
    SELECT DISTINCT championship_id, team_id, group_name
    FROM championship_results
    WHERE championship_id IN (5, 8, 9)
      AND group_name IS NOT NULL
      AND group_name <> ''
) c
CROSS JOIN (VALUES ('2023/2024'), ('2026/2027')) AS s(season)
ON CONFLICT DO NOTHING;

-- FIFA World Cup finished playoff for 2022/2023.
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, playoff_round, bracket_slot, went_extra_time, went_penalties, home_penalty_score, away_penalty_score)
VALUES
    (500,8,16,14,2,1,'finished','2022/2023','2022-12-09 18:00:00+00','playoff','QF',1,FALSE,FALSE,0,0),
    (501,8,13,17,1,1,'finished','2022/2023','2022-12-09 22:00:00+00','playoff','QF',2,TRUE,TRUE,4,2),
    (502,8,11,19,3,1,'finished','2022/2023','2022-12-10 18:00:00+00','playoff','QF',3,FALSE,FALSE,0,0),
    (503,8,18,20,0,0,'finished','2022/2023','2022-12-10 22:00:00+00','playoff','QF',4,TRUE,TRUE,3,4),
    (504,8,16,13,2,0,'finished','2022/2023','2022-12-13 22:00:00+00','playoff','SF',1,FALSE,FALSE,0,0),
    (505,8,11,20,1,2,'finished','2022/2023','2022-12-14 22:00:00+00','playoff','SF',2,FALSE,FALSE,0,0),
    (506,8,16,20,3,3,'finished','2022/2023','2022-12-18 18:00:00+00','playoff','F',1,TRUE,TRUE,4,2)
ON CONFLICT (id) DO NOTHING;

-- FIFA World Cup future playoff, including unknown pairs for admin-facing N/A rendering.
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, playoff_round, bracket_slot)
VALUES
    (520,8,16,15,0,0,'scheduled','2026/2027','2026-07-04 18:00:00+00','playoff','QF',1),
    (521,8,14,12,0,0,'scheduled','2026/2027','2026-07-04 22:00:00+00','playoff','QF',2),
    (522,8,13,11,0,0,'scheduled','2026/2027','2026-07-05 18:00:00+00','playoff','QF',3),
    (523,8,17,18,0,0,'scheduled','2026/2027','2026-07-05 22:00:00+00','playoff','QF',4),
    (524,8,NULL,NULL,0,0,'scheduled','2026/2027','2026-07-08 22:00:00+00','playoff','SF',1),
    (525,8,NULL,NULL,0,0,'scheduled','2026/2027','2026-07-09 22:00:00+00','playoff','SF',2),
    (526,8,NULL,NULL,0,0,'scheduled','2026/2027','2026-07-12 21:00:00+00','playoff','F',1)
ON CONFLICT (id) DO NOTHING;
