INSERT INTO championship_seasons (championship_id, season)
VALUES (2, '2024/2025'), (2, '2023/2024')
ON CONFLICT DO NOTHING;

INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
SELECT 2, season, team_id, position, points, group_name
FROM (
  SELECT DISTINCT ON (season, team_id)
    season, team_id, position, points, group_name
  FROM championship_results
  WHERE championship_id IN (3, 4)
  ORDER BY season, team_id, championship_id
) moved_laliga_results
ON CONFLICT (championship_id, season, team_id) DO UPDATE SET
  position = EXCLUDED.position,
  points = EXCLUDED.points,
  group_name = EXCLUDED.group_name;

DELETE FROM championship_results WHERE championship_id IN (3, 4);
UPDATE matches SET championship_id = 2 WHERE championship_id IN (3, 4);
DELETE FROM championships WHERE id IN (3, 4) AND name = 'La Liga';

ALTER TABLE team_squads
  ADD COLUMN IF NOT EXISTS lineup_order INT;

INSERT INTO players (id, full_name, position, appearances, goals, assists, nationality, market_value, photo_url)
VALUES
  (201, 'Ederson', 'GK', 0, 0, 0, 'Brazil', 35000000, 'https://ui-avatars.com/api/?name=Ederson&background=1d4ed8&color=fff'),
  (202, 'Ruben Dias', 'DF', 0, 0, 0, 'Portugal', 80000000, 'https://ui-avatars.com/api/?name=Ruben+Dias&background=1d4ed8&color=fff'),
  (203, 'John Stones', 'DF', 0, 0, 0, 'England', 38000000, 'https://ui-avatars.com/api/?name=John+Stones&background=1d4ed8&color=fff'),
  (204, 'Kyle Walker', 'DF', 0, 0, 0, 'England', 13000000, 'https://ui-avatars.com/api/?name=Kyle+Walker&background=1d4ed8&color=fff'),
  (205, 'Josko Gvardiol', 'DF', 0, 0, 0, 'Croatia', 75000000, 'https://ui-avatars.com/api/?name=Josko+Gvardiol&background=1d4ed8&color=fff'),
  (206, 'Bernardo Silva', 'MF', 0, 0, 0, 'Portugal', 60000000, 'https://ui-avatars.com/api/?name=Bernardo+Silva&background=1d4ed8&color=fff'),
  (207, 'Ilkay Gundogan', 'MF', 0, 0, 0, 'Germany', 12000000, 'https://ui-avatars.com/api/?name=Ilkay+Gundogan&background=1d4ed8&color=fff'),
  (208, 'Jack Grealish', 'FW', 0, 0, 0, 'England', 35000000, 'https://ui-avatars.com/api/?name=Jack+Grealish&background=1d4ed8&color=fff'),
  (209, 'Jeremy Doku', 'FW', 0, 0, 0, 'Belgium', 65000000, 'https://ui-avatars.com/api/?name=Jeremy+Doku&background=1d4ed8&color=fff'),
  (210, 'Matheus Nunes', 'MF', 0, 0, 0, 'Portugal', 40000000, 'https://ui-avatars.com/api/?name=Matheus+Nunes&background=1d4ed8&color=fff'),
  (211, 'Stefan Ortega', 'GK', 0, 0, 0, 'Germany', 9000000, 'https://ui-avatars.com/api/?name=Stefan+Ortega&background=1d4ed8&color=fff'),
  (212, 'Nathan Ake', 'DF', 0, 0, 0, 'Netherlands', 40000000, 'https://ui-avatars.com/api/?name=Nathan+Ake&background=1d4ed8&color=fff'),
  (213, 'Savinho', 'FW', 0, 0, 0, 'Brazil', 50000000, 'https://ui-avatars.com/api/?name=Savinho&background=1d4ed8&color=fff'),
  (214, 'Rico Lewis', 'DF', 0, 0, 0, 'England', 38000000, 'https://ui-avatars.com/api/?name=Rico+Lewis&background=1d4ed8&color=fff'),
  (215, 'Manuel Akanji', 'DF', 0, 0, 0, 'Switzerland', 45000000, 'https://ui-avatars.com/api/?name=Manuel+Akanji&background=1d4ed8&color=fff'),
  (216, 'Alisson Becker', 'GK', 0, 0, 0, 'Brazil', 28000000, 'https://ui-avatars.com/api/?name=Alisson+Becker&background=b91c1c&color=fff'),
  (217, 'Trent Alexander-Arnold', 'DF', 0, 0, 0, 'England', 75000000, 'https://ui-avatars.com/api/?name=Trent+Alexander-Arnold&background=b91c1c&color=fff'),
  (218, 'Ibrahima Konate', 'DF', 0, 0, 0, 'France', 45000000, 'https://ui-avatars.com/api/?name=Ibrahima+Konate&background=b91c1c&color=fff'),
  (219, 'Andrew Robertson', 'DF', 0, 0, 0, 'Scotland', 30000000, 'https://ui-avatars.com/api/?name=Andrew+Robertson&background=b91c1c&color=fff'),
  (220, 'Alexis Mac Allister', 'MF', 0, 0, 0, 'Argentina', 75000000, 'https://ui-avatars.com/api/?name=Alexis+Mac+Allister&background=b91c1c&color=fff'),
  (221, 'Dominik Szoboszlai', 'MF', 0, 0, 0, 'Hungary', 75000000, 'https://ui-avatars.com/api/?name=Dominik+Szoboszlai&background=b91c1c&color=fff'),
  (222, 'Luis Diaz', 'FW', 0, 0, 0, 'Colombia', 85000000, 'https://ui-avatars.com/api/?name=Luis+Diaz&background=b91c1c&color=fff'),
  (223, 'Darwin Nunez', 'FW', 0, 0, 0, 'Uruguay', 65000000, 'https://ui-avatars.com/api/?name=Darwin+Nunez&background=b91c1c&color=fff'),
  (224, 'Diogo Jota', 'FW', 0, 0, 0, 'Portugal', 50000000, 'https://ui-avatars.com/api/?name=Diogo+Jota&background=b91c1c&color=fff'),
  (225, 'Cody Gakpo', 'FW', 0, 0, 0, 'Netherlands', 55000000, 'https://ui-avatars.com/api/?name=Cody+Gakpo&background=b91c1c&color=fff'),
  (226, 'Caoimhin Kelleher', 'GK', 0, 0, 0, 'Ireland', 22000000, 'https://ui-avatars.com/api/?name=Caoimhin+Kelleher&background=b91c1c&color=fff'),
  (227, 'Joe Gomez', 'DF', 0, 0, 0, 'England', 28000000, 'https://ui-avatars.com/api/?name=Joe+Gomez&background=b91c1c&color=fff'),
  (228, 'Curtis Jones', 'MF', 0, 0, 0, 'England', 35000000, 'https://ui-avatars.com/api/?name=Curtis+Jones&background=b91c1c&color=fff'),
  (229, 'Harvey Elliott', 'MF', 0, 0, 0, 'England', 40000000, 'https://ui-avatars.com/api/?name=Harvey+Elliott&background=b91c1c&color=fff'),
  (230, 'Conor Bradley', 'DF', 0, 0, 0, 'Northern Ireland', 20000000, 'https://ui-avatars.com/api/?name=Conor+Bradley&background=b91c1c&color=fff')
ON CONFLICT (id) DO UPDATE SET
  full_name = EXCLUDED.full_name,
  position = EXCLUDED.position,
  nationality = EXCLUDED.nationality,
  market_value = EXCLUDED.market_value,
  photo_url = EXCLUDED.photo_url;

INSERT INTO team_squads (team_id, player_id, season, shirt_number, lineup_order)
VALUES
  (1, 201, '2025/2026', 31, 1), (1, 204, '2025/2026', 2, 2), (1, 202, '2025/2026', 3, 3),
  (1, 203, '2025/2026', 5, 4), (1, 205, '2025/2026', 24, 5), (1, 15, '2025/2026', 16, 6),
  (1, 13, '2025/2026', 17, 7), (1, 206, '2025/2026', 20, 8), (1, 16, '2025/2026', 47, 9),
  (1, 208, '2025/2026', 10, 10), (1, 1, '2025/2026', 9, 11), (1, 211, '2025/2026', 18, 12),
  (1, 212, '2025/2026', 6, 13), (1, 207, '2025/2026', 19, 14), (1, 209, '2025/2026', 11, 15),
  (1, 210, '2025/2026', 27, 16), (1, 213, '2025/2026', 26, 17), (1, 214, '2025/2026', 82, 18),
  (1, 215, '2025/2026', 25, 19),
  (2, 216, '2025/2026', 1, 1), (2, 217, '2025/2026', 66, 2), (2, 14, '2025/2026', 4, 3),
  (2, 218, '2025/2026', 5, 4), (2, 219, '2025/2026', 26, 5), (2, 220, '2025/2026', 10, 6),
  (2, 221, '2025/2026', 8, 7), (2, 228, '2025/2026', 17, 8), (2, 2, '2025/2026', 11, 9),
  (2, 222, '2025/2026', 7, 10), (2, 223, '2025/2026', 9, 11), (2, 226, '2025/2026', 62, 12),
  (2, 227, '2025/2026', 2, 13), (2, 224, '2025/2026', 20, 14), (2, 225, '2025/2026', 18, 15),
  (2, 229, '2025/2026', 19, 16), (2, 230, '2025/2026', 84, 17)
ON CONFLICT (team_id, player_id, season) DO UPDATE SET
  shirt_number = EXCLUDED.shirt_number,
  lineup_order = EXCLUDED.lineup_order;
