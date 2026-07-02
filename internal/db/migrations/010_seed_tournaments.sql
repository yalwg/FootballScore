-- Extra clubs for full leagues
INSERT INTO teams (id, name, short_name, team_type)
VALUES
    (21, 'Chelsea', 'CHE', 'club'),
    (22, 'Tottenham', 'TOT', 'club'),
    (23, 'Manchester United', 'MUN', 'club'),
    (24, 'Newcastle United', 'NEW', 'club'),
    (25, 'Aston Villa', 'AVL', 'club'),
    (26, 'Brighton', 'BHA', 'club'),
    (27, 'West Ham', 'WHU', 'club'),
    (28, 'Crystal Palace', 'CRY', 'club'),
    (29, 'Fulham', 'FUL', 'club'),
    (30, 'Brentford', 'BRE', 'club'),
    (31, 'Wolverhampton', 'WOL', 'club'),
    (32, 'Everton', 'EVE', 'club'),
    (33, 'Bournemouth', 'BOU', 'club'),
    (34, 'Nottingham Forest', 'NFO', 'club'),
    (35, 'Leicester City', 'LEI', 'club'),
    (36, 'Ipswich Town', 'IPS', 'club'),
    (37, 'Southampton', 'SOU', 'club'),
    (38, 'Atletico Madrid', 'ATM', 'club'),
    (39, 'Napoli', 'NAP', 'club'),
    (40, 'RB Leipzig', 'RBL', 'club'),
    (41, 'Sevilla', 'SEV', 'club'),
    (42, 'Roma', 'ROM', 'club')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, short_name = EXCLUDED.short_name;

INSERT INTO teams (id, name, short_name, team_type)
VALUES
    (43, 'Croatia', 'CRO', 'national'),
    (44, 'Switzerland', 'SUI', 'national'),
    (45, 'Denmark', 'DEN', 'national'),
    (46, 'Austria', 'AUT', 'national'),
    (47, 'Turkey', 'TUR', 'national'),
    (48, 'Scotland', 'SCO', 'national'),
    (49, 'Ukraine', 'UKR', 'national'),
    (50, 'Poland', 'POL', 'national')
ON CONFLICT (id) DO UPDATE SET team_type = 'national';

-- Premier League: 20 teams, two seasons
DELETE FROM championship_results WHERE championship_id = 1;

INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
SELECT 1, s.season, t.id, 0, 0, NULL
FROM (VALUES ('2024/2025'), ('2025/2026')) AS s(season)
CROSS JOIN (VALUES (1),(2),(3),(21),(22),(23),(24),(25),(26),(27),(28),(29),(30),(31),(32),(33),(34),(35),(36),(37)) AS t(id)
ON CONFLICT DO NOTHING;

-- UCL 2025/2026 groups A-H
DELETE FROM championship_results WHERE championship_id = 5 AND season = '2025/2026';

INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
VALUES
    (5,'2025/2026',1,0,0,'A'),(5,'2025/2026',4,0,0,'A'),(5,'2025/2026',9,0,0,'A'),(5,'2025/2026',6,0,0,'A'),
    (5,'2025/2026',2,0,0,'B'),(5,'2025/2026',5,0,0,'B'),(5,'2025/2026',10,0,0,'B'),(5,'2025/2026',7,0,0,'B'),
    (5,'2025/2026',3,0,0,'C'),(5,'2025/2026',8,0,0,'C'),(5,'2025/2026',21,0,0,'C'),(5,'2025/2026',22,0,0,'C'),
    (5,'2025/2026',23,0,0,'D'),(5,'2025/2026',24,0,0,'D'),(5,'2025/2026',38,0,0,'D'),(5,'2025/2026',39,0,0,'D'),
    (5,'2025/2026',25,0,0,'E'),(5,'2025/2026',26,0,0,'E'),(5,'2025/2026',40,0,0,'E'),(5,'2025/2026',41,0,0,'E'),
    (5,'2025/2026',27,0,0,'F'),(5,'2025/2026',28,0,0,'F'),(5,'2025/2026',42,0,0,'F'),(5,'2025/2026',31,0,0,'F'),
    (5,'2025/2026',29,0,0,'G'),(5,'2025/2026',30,0,0,'G'),(5,'2025/2026',32,0,0,'G'),(5,'2025/2026',33,0,0,'G'),
    (5,'2025/2026',34,0,0,'H'),(5,'2025/2026',35,0,0,'H'),(5,'2025/2026',36,0,0,'H'),(5,'2025/2026',37,0,0,'H')
ON CONFLICT DO NOTHING;

-- Euro 2024/2025 groups A-F
DELETE FROM championship_results WHERE championship_id = 9 AND season = '2024/2025';

INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
VALUES
    (9,'2024/2025',14,0,0,'A'),(9,'2024/2025',12,0,0,'A'),(9,'2024/2025',11,0,0,'A'),(9,'2024/2025',43,0,0,'A'),
    (9,'2024/2025',13,0,0,'B'),(9,'2024/2025',17,0,0,'B'),(9,'2024/2025',18,0,0,'B'),(9,'2024/2025',44,0,0,'B'),
    (9,'2024/2025',16,0,0,'C'),(9,'2024/2025',15,0,0,'C'),(9,'2024/2025',45,0,0,'C'),(9,'2024/2025',46,0,0,'C'),
    (9,'2024/2025',19,0,0,'D'),(9,'2024/2025',20,0,0,'D'),(9,'2024/2025',47,0,0,'D'),(9,'2024/2025',48,0,0,'D'),
    (9,'2024/2025',49,0,0,'E'),(9,'2024/2025',50,0,0,'E'),(9,'2024/2025',44,0,0,'E'),(9,'2024/2025',46,0,0,'E'),
    (9,'2024/2025',47,0,0,'F'),(9,'2024/2025',48,0,0,'F'),(9,'2024/2025',43,0,0,'F'),(9,'2024/2025',45,0,0,'F')
ON CONFLICT DO NOTHING;

-- World Cup groups A-D (expanded)
DELETE FROM championship_results WHERE championship_id = 8 AND season = '2022/2023';

INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
VALUES
    (8,'2022/2023',16,0,0,'A'),(8,'2022/2023',15,0,0,'A'),(8,'2022/2023',45,0,0,'A'),(8,'2022/2023',46,0,0,'A'),
    (8,'2022/2023',14,0,0,'B'),(8,'2022/2023',12,0,0,'B'),(8,'2022/2023',43,0,0,'B'),(8,'2022/2023',47,0,0,'B'),
    (8,'2022/2023',13,0,0,'C'),(8,'2022/2023',11,0,0,'C'),(8,'2022/2023',48,0,0,'C'),(8,'2022/2023',49,0,0,'C'),
    (8,'2022/2023',17,0,0,'D'),(8,'2022/2023',18,0,0,'D'),(8,'2022/2023',19,0,0,'D'),(8,'2022/2023',20,0,0,'D')
ON CONFLICT DO NOTHING;

-- PL league matches 2025/2026 rounds 1-6
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, round_number)
VALUES
    (100,1,1,21,3,1,'finished','2025/2026','2025-08-16','league',1),
    (101,1,2,22,2,2,'finished','2025/2026','2025-08-16','league',1),
    (102,1,3,23,1,0,'finished','2025/2026','2025-08-17','league',1),
    (103,1,24,25,2,1,'finished','2025/2026','2025-08-17','league',1),
    (104,1,26,27,0,0,'finished','2025/2026','2025-08-17','league',1),
    (105,1,28,29,1,2,'finished','2025/2026','2025-08-18','league',1),
    (106,1,30,31,2,0,'finished','2025/2026','2025-08-18','league',1),
    (107,1,32,33,1,1,'finished','2025/2026','2025-08-18','league',1),
    (108,1,34,35,0,1,'finished','2025/2026','2025-08-19','league',1),
    (109,1,36,37,1,3,'finished','2025/2026','2025-08-19','league',1),
    (110,1,21,2,0,2,'finished','2025/2026','2025-08-23','league',2),
    (111,1,22,3,1,1,'finished','2025/2026','2025-08-23','league',2),
    (112,1,23,1,1,2,'finished','2025/2026','2025-08-24','league',2),
    (113,1,25,24,3,0,'finished','2025/2026','2025-08-24','league',2),
    (114,1,27,26,2,2,'finished','2025/2026','2025-08-24','league',2),
    (115,1,29,28,0,0,'finished','2025/2026','2025-08-25','league',2),
    (116,1,31,30,1,0,'finished','2025/2026','2025-08-25','league',2),
    (117,1,33,32,2,1,'finished','2025/2026','2025-08-25','league',2),
    (118,1,35,34,1,1,'finished','2025/2026','2025-08-26','league',2),
    (119,1,37,36,2,0,'finished','2025/2026','2025-08-26','league',2),
    (120,1,1,22,4,1,'finished','2025/2026','2025-09-01','league',3),
    (121,1,3,21,2,0,'finished','2025/2026','2025-09-01','league',3),
    (122,1,2,23,3,2,'finished','2025/2026','2025-09-02','league',3),
    (123,1,24,26,1,0,'finished','2025/2026','2025-09-02','league',3),
    (124,1,25,27,2,2,'finished','2025/2026','2025-09-02','league',3),
    (125,1,28,30,0,1,'finished','2025/2026','2025-09-03','league',3),
    (126,1,29,31,1,1,'finished','2025/2026','2025-09-03','league',3),
    (127,1,32,34,2,0,'finished','2025/2026','2025-09-03','league',3),
    (128,1,33,35,1,2,'finished','2025/2026','2025-09-04','league',3),
    (129,1,36,37,0,0,'finished','2025/2026','2025-09-04','league',3),
    (130,1,21,3,1,2,'finished','2025/2026','2025-09-14','league',4),
    (131,1,22,1,1,3,'finished','2025/2026','2025-09-14','league',4),
    (132,1,23,2,0,1,'finished','2025/2026','2025-09-15','league',4),
    (133,1,26,24,2,1,'finished','2025/2026','2025-09-15','league',4),
    (134,1,27,25,0,2,'finished','2025/2026','2025-09-15','league',4),
    (135,1,30,28,3,1,'finished','2025/2026','2025-09-16','league',4),
    (136,1,31,29,2,2,'finished','2025/2026','2025-09-16','league',4),
    (137,1,34,32,1,0,'finished','2025/2026','2025-09-16','league',4),
    (138,1,35,33,1,1,'finished','2025/2026','2025-09-17','league',4),
    (139,1,37,36,2,1,'finished','2025/2026','2025-09-17','league',4)
ON CONFLICT (id) DO NOTHING;

-- PL 2024/2025 sample rounds
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, round_number)
VALUES
    (150,1,1,2,1,1,'finished','2024/2025','2024-08-17','league',1),
    (151,1,3,21,2,0,'finished','2024/2025','2024-08-17','league',1),
    (152,1,22,23,3,1,'finished','2024/2025','2024-08-18','league',1),
    (153,1,24,25,0,2,'finished','2024/2025','2024-08-18','league',1),
    (154,1,26,27,1,0,'finished','2024/2025','2024-08-18','league',1),
    (155,1,28,29,2,2,'finished','2024/2025','2024-08-19','league',1),
    (156,1,30,31,1,1,'finished','2024/2025','2024-08-19','league',1),
    (157,1,32,33,0,1,'finished','2024/2025','2024-08-19','league',1),
    (158,1,34,35,2,0,'finished','2024/2025','2024-08-20','league',1),
    (159,1,36,37,1,1,'finished','2024/2025','2024-08-20','league',1)
ON CONFLICT (id) DO NOTHING;

-- UCL group stage sample
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, round_number, group_name)
VALUES
    (200,5,1,4,2,1,'finished','2025/2026','2025-09-17','group',1,'A'),
    (201,5,9,6,1,1,'finished','2025/2026','2025-09-17','group',1,'A'),
    (202,5,4,9,3,0,'finished','2025/2026','2025-10-01','group',2,'A'),
    (203,5,6,1,0,2,'finished','2025/2026','2025-10-01','group',2,'A'),
    (204,5,2,5,2,2,'finished','2025/2026','2025-09-18','group',1,'B'),
    (205,5,10,7,1,0,'finished','2025/2026','2025-09-18','group',1,'B'),
    (206,5,3,8,1,0,'finished','2025/2026','2025-09-19','group',1,'C'),
    (207,5,21,22,2,2,'finished','2025/2026','2025-09-19','group',1,'C'),
    (208,5,23,24,0,1,'finished','2025/2026','2025-09-20','group',1,'D'),
    (209,5,38,39,2,0,'finished','2025/2026','2025-09-20','group',1,'D'),
    (210,5,25,26,1,1,'finished','2025/2026','2025-09-21','group',1,'E'),
    (211,5,40,41,3,2,'finished','2025/2026','2025-09-21','group',1,'E'),
    (212,5,27,28,0,0,'finished','2025/2026','2025-09-22','group',1,'F'),
    (213,5,42,31,1,2,'finished','2025/2026','2025-09-22','group',1,'F'),
    (214,5,29,30,2,1,'finished','2025/2026','2025-09-23','group',1,'G'),
    (215,5,32,33,0,2,'finished','2025/2026','2025-09-23','group',1,'G'),
    (216,5,34,35,1,0,'finished','2025/2026','2025-09-24','group',1,'H'),
    (217,5,36,37,1,3,'finished','2025/2026','2025-09-24','group',1,'H')
ON CONFLICT (id) DO NOTHING;

-- UCL playoff 2025/2026
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, playoff_round, bracket_slot)
VALUES
    (300,5,1,23,2,1,'finished','2025/2026','2026-02-18','playoff','R16',1),
    (301,5,4,24,3,2,'finished','2025/2026','2026-02-18','playoff','R16',2),
    (302,5,2,21,1,0,'finished','2025/2026','2026-02-19','playoff','R16',3),
    (303,5,9,22,2,2,'finished','2025/2026','2026-02-19','playoff','R16',4),
    (304,5,3,25,1,1,'finished','2025/2026','2026-02-25','playoff','R16',5),
    (305,5,5,26,0,1,'finished','2025/2026','2026-02-25','playoff','R16',6),
    (306,5,6,38,2,0,'finished','2025/2026','2026-02-26','playoff','R16',7),
    (307,5,10,39,1,2,'finished','2025/2026','2026-02-26','playoff','R16',8),
    (308,5,1,4,1,0,'finished','2025/2026','2026-04-08','playoff','QF',1),
    (309,5,2,9,2,1,'finished','2025/2026','2026-04-08','playoff','QF',2),
    (310,5,26,3,0,2,'finished','2025/2026','2026-04-09','playoff','QF',3),
    (311,5,6,39,3,1,'finished','2025/2026','2026-04-09','playoff','QF',4),
    (312,5,1,2,2,2,'finished','2025/2026','2026-04-29','playoff','SF',1),
    (313,5,3,6,1,0,'finished','2025/2026','2026-04-29','playoff','SF',2),
    (314,5,1,3,3,1,'finished','2025/2026','2026-05-31','playoff','F',1)
ON CONFLICT (id) DO NOTHING;

-- Euro group + playoff
INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, round_number, group_name)
VALUES
    (400,9,14,12,1,0,'finished','2024/2025','2024-06-15','group',1,'A'),
    (401,9,11,43,2,1,'finished','2024/2025','2024-06-15','group',1,'A'),
    (402,9,13,17,1,1,'finished','2024/2025','2024-06-16','group',1,'B'),
    (403,9,18,44,0,1,'finished','2024/2025','2024-06-16','group',1,'B'),
    (404,9,16,15,2,0,'finished','2024/2025','2024-06-17','group',1,'C'),
    (405,9,45,46,1,1,'finished','2024/2025','2024-06-17','group',1,'C'),
    (406,9,19,20,0,0,'finished','2024/2025','2024-06-18','group',1,'D'),
    (407,9,47,48,2,1,'finished','2024/2025','2024-06-18','group',1,'D')
ON CONFLICT (id) DO NOTHING;

INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date, stage, playoff_round, bracket_slot)
VALUES
    (450,9,14,13,2,1,'finished','2024/2025','2024-07-05','playoff','QF',1),
    (451,9,12,16,1,0,'finished','2024/2025','2024-07-05','playoff','QF',2),
    (452,9,19,47,0,2,'finished','2024/2025','2024-07-06','playoff','QF',3),
    (453,9,11,45,1,1,'finished','2024/2025','2024-07-06','playoff','QF',4),
    (454,9,14,12,2,1,'finished','2024/2025','2024-07-10','playoff','SF',1),
    (455,9,47,11,1,2,'finished','2024/2025','2024-07-10','playoff','SF',2),
    (456,9,14,11,2,1,'finished','2024/2025','2024-07-14','playoff','F',1)
ON CONFLICT (id) DO NOTHING;

-- Mark old PL matches as league stage
UPDATE matches SET stage = 'league', round_number = COALESCE(round_number, id) WHERE championship_id = 1 AND stage = 'league' AND round_number IS NULL;
