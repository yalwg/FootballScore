-- National teams and championships
INSERT INTO championships (id, name, type)
VALUES
    (8, 'FIFA World Cup', 'national_teams'),
    (9, 'UEFA European Championship', 'national_teams')
ON CONFLICT (id) DO UPDATE SET type = EXCLUDED.type;

INSERT INTO teams (id, name, short_name, team_type)
VALUES
    (11, 'England', 'ENG', 'national'),
    (12, 'France', 'FRA', 'national'),
    (13, 'Germany', 'GER', 'national'),
    (14, 'Spain', 'ESP', 'national'),
    (15, 'Brazil', 'BRA', 'national'),
    (16, 'Argentina', 'ARG', 'national'),
    (17, 'Italy', 'ITA', 'national'),
    (18, 'Portugal', 'POR', 'national'),
    (19, 'Netherlands', 'NED', 'national'),
    (20, 'Belgium', 'BEL', 'national')
ON CONFLICT (id) DO UPDATE SET team_type = EXCLUDED.team_type;

UPDATE championships SET type = 'national_clubs' WHERE id IN (1, 2, 3, 4, 6, 7);
UPDATE championships SET type = 'international_clubs' WHERE id = 5;

UPDATE players SET nationality = 'Norway', market_value = 180000000 WHERE id = 1;
UPDATE players SET nationality = 'Egypt', market_value = 120000000 WHERE id = 2;
UPDATE players SET nationality = 'England', market_value = 140000000 WHERE id = 3;
UPDATE players SET nationality = 'England', market_value = 150000000 WHERE id = 4;
UPDATE players SET nationality = 'Poland', market_value = 25000000 WHERE id = 5;
UPDATE players SET nationality = 'Argentina', market_value = 110000000 WHERE id = 6;
UPDATE players SET nationality = 'Serbia', market_value = 70000000 WHERE id = 7;
UPDATE players SET nationality = 'Portugal', market_value = 90000000 WHERE id = 8;
UPDATE players SET nationality = 'England', market_value = 130000000 WHERE id = 9;
UPDATE players SET nationality = 'Germany', market_value = 120000000 WHERE id = 10;
UPDATE players SET nationality = 'Germany', market_value = 40000000 WHERE id = 11;
UPDATE players SET nationality = 'Brazil', market_value = 150000000 WHERE id = 12;

INSERT INTO players (id, full_name, position, appearances, goals, assists, nationality, market_value)
VALUES
    (13, 'Kevin De Bruyne', 'MF', 28, 8, 18, 'Belgium', 70000000),
    (14, 'Virgil van Dijk', 'DF', 30, 2, 1, 'Netherlands', 45000000),
    (15, 'Rodri', 'MF', 32, 6, 9, 'Spain', 110000000),
    (16, 'Phil Foden', 'MF', 29, 12, 14, 'England', 100000000),
    (17, 'Declan Rice', 'MF', 31, 4, 6, 'England', 95000000),
    (18, 'Martin Odegaard', 'MF', 30, 10, 12, 'Norway', 90000000),
    (19, 'William Saliba', 'DF', 32, 2, 1, 'France', 80000000),
    (20, 'Alisson Becker', 'GK', 30, 0, 0, 'Brazil', 35000000),
    (21, 'Ederson', 'GK', 28, 0, 1, 'Brazil', 40000000),
    (22, 'Thibaut Courtois', 'GK', 25, 0, 0, 'Belgium', 45000000),
    (23, 'Federico Valverde', 'MF', 31, 7, 8, 'Uruguay', 120000000),
    (24, 'Antonio Rudiger', 'DF', 28, 3, 1, 'Germany', 40000000),
    (25, 'Pedri', 'MF', 27, 5, 10, 'Spain', 100000000),
    (26, 'Gavi', 'MF', 24, 3, 5, 'Spain', 90000000),
    (27, 'Marc-Andre ter Stegen', 'GK', 26, 0, 0, 'Germany', 30000000),
    (28, 'Lamine Yamal', 'FW', 22, 11, 15, 'Spain', 150000000),
    (29, 'Nicolo Barella', 'MF', 30, 6, 9, 'Italy', 75000000),
    (30, 'Alessandro Bastoni', 'DF', 29, 2, 3, 'Italy', 70000000),
    (31, 'Theo Hernandez', 'DF', 28, 4, 6, 'France', 65000000),
    (32, 'Victor Osimhen', 'FW', 26, 20, 4, 'Nigeria', 100000000),
    (33, 'Khvicha Kvaratskhelia', 'FW', 28, 14, 11, 'Georgia', 80000000),
    (34, 'Rafael Leao', 'FW', 30, 14, 10, 'Portugal', 85000000),
    (35, 'Manuel Neuer', 'GK', 20, 0, 0, 'Germany', 5000000),
    (36, 'Joshua Kimmich', 'MF', 30, 3, 12, 'Germany', 60000000),
    (37, 'Leroy Sane', 'FW', 28, 9, 7, 'Germany', 55000000),
    (38, 'Bruno Fernandes', 'MF', 31, 12, 15, 'Portugal', 70000000),
    (39, 'Bernardo Silva', 'MF', 30, 8, 11, 'Portugal', 80000000),
    (40, 'Cristiano Ronaldo', 'FW', 25, 18, 5, 'Portugal', 15000000),
    (41, 'Lionel Messi', 'FW', 24, 16, 14, 'Argentina', 25000000),
    (42, 'Kylian Mbappe', 'FW', 28, 22, 8, 'France', 180000000),
    (43, 'Nico Williams', 'FW', 27, 9, 12, 'Spain', 90000000),
    (44, 'Florian Wirtz', 'MF', 29, 15, 13, 'Germany', 130000000),
    (45, 'Harry Maguire', 'DF', 22, 1, 0, 'England', 20000000),
    (46, 'Jordan Pickford', 'GK', 32, 0, 0, 'England', 22000000),
    (47, 'Frenkie de Jong', 'MF', 26, 2, 6, 'Netherlands', 60000000),
    (48, 'Memphis Depay', 'FW', 24, 10, 5, 'Netherlands', 30000000),
    (49, 'Romelu Lukaku', 'FW', 27, 14, 3, 'Belgium', 35000000),
    (50, 'Gabriel Martinelli', 'FW', 28, 11, 7, 'Brazil', 75000000)
ON CONFLICT (id) DO UPDATE SET
    nationality = EXCLUDED.nationality,
    market_value = EXCLUDED.market_value;

INSERT INTO championship_results (championship_id, season, team_id, position, points)
VALUES
    (8, '2022/2023', 16, 1, 0),
    (8, '2022/2023', 15, 2, 0),
    (8, '2022/2023', 12, 3, 0),
    (8, '2022/2023', 14, 4, 0),
    (9, '2024/2025', 14, 1, 0),
    (9, '2024/2025', 12, 2, 0),
    (9, '2024/2025', 11, 3, 0),
    (9, '2024/2025', 13, 4, 0),
    (1, '2024/2025', 1, 1, 91),
    (1, '2024/2025', 2, 2, 82),
    (1, '2024/2025', 3, 3, 78),
    (2, '2024/2025', 4, 1, 88),
    (2, '2024/2025', 5, 2, 81)
ON CONFLICT (championship_id, season, team_id) DO NOTHING;

INSERT INTO team_squads (team_id, player_id, season)
SELECT v.team_id, v.player_id, v.season
FROM (VALUES
    (1, 1, '2025/2026'), (1, 13, '2025/2026'), (1, 21, '2025/2026'), (1, 16, '2025/2026'),
    (2, 2, '2025/2026'), (2, 14, '2025/2026'), (2, 20, '2025/2026'), (2, 50, '2025/2026'),
    (3, 3, '2025/2026'), (3, 17, '2025/2026'), (3, 18, '2025/2026'), (3, 19, '2025/2026'),
    (4, 4, '2025/2026'), (4, 12, '2025/2026'), (4, 23, '2025/2026'), (4, 24, '2025/2026'), (4, 22, '2025/2026'),
    (5, 5, '2025/2026'), (5, 25, '2025/2026'), (5, 26, '2025/2026'), (5, 28, '2025/2026'), (5, 27, '2025/2026'),
    (6, 6, '2025/2026'), (6, 29, '2025/2026'), (6, 30, '2025/2026'),
    (7, 7, '2025/2026'), (7, 31, '2025/2026'),
    (8, 8, '2025/2026'), (8, 33, '2025/2026'),
    (9, 9, '2025/2026'), (9, 36, '2025/2026'), (9, 35, '2025/2026'), (9, 37, '2025/2026'), (9, 44, '2025/2026'),
    (10, 10, '2025/2026'), (10, 11, '2025/2026'),
    (11, 16, '2025/2026'), (11, 17, '2025/2026'), (11, 3, '2025/2026'), (11, 45, '2025/2026'), (11, 46, '2025/2026'),
    (12, 42, '2025/2026'), (12, 31, '2025/2026'), (12, 49, '2025/2026'),
    (13, 44, '2025/2026'), (13, 36, '2025/2026'), (13, 35, '2025/2026'),
    (14, 43, '2025/2026'), (14, 25, '2025/2026'), (14, 15, '2025/2026'), (14, 28, '2025/2026'),
    (15, 50, '2025/2026'), (15, 20, '2025/2026'),
    (16, 41, '2025/2026'), (16, 6, '2025/2026')
) AS v(team_id, player_id, season)
ON CONFLICT DO NOTHING;

INSERT INTO transfers (player_id, from_team_id, to_team_id, fee, transfer_date, season)
VALUES
    (9, 1, 9, 100000000, '2023-08-01', '2023/2024'),
    (12, 10, 4, 85000000, '2024-07-15', '2024/2025'),
    (13, 2, 1, 70000000, '2023-07-01', '2023/2024'),
    (32, 6, 7, 75000000, '2024-08-20', '2024/2025'),
    (44, 10, 9, 120000000, '2025-07-01', '2025/2026'),
    (42, 4, 12, 0, '2024-07-01', '2024/2025'),
    (41, 5, 16, 0, '2023-07-15', '2023/2024'),
    (38, 3, 2, 65000000, '2020-01-30', '2019/2020'),
    (33, 8, 6, 70000000, '2025-01-15', '2024/2025'),
    (50, 3, 2, 55000000, '2023-07-20', '2023/2024');

INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date)
VALUES
    (13, 8, 16, 15, 3, 2, 'finished', '2022/2023', '2022-12-18'),
    (14, 8, 14, 12, 1, 0, 'finished', '2022/2023', '2022-12-10'),
    (15, 9, 14, 12, 2, 1, 'finished', '2024/2025', '2024-07-14'),
    (16, 9, 11, 13, 1, 1, 'finished', '2024/2025', '2024-07-10'),
    (17, 1, 1, 2, 0, 0, 'scheduled', '2025/2026', '2026-06-15'),
    (18, 5, 4, 9, 0, 0, 'scheduled', '2025/2026', '2026-06-20'),
    (19, 6, 6, 8, 0, 0, 'scheduled', '2025/2026', '2026-06-22')
ON CONFLICT (id) DO NOTHING;

INSERT INTO match_player_stats (match_id, player_id, team_id, minutes_played, goals, assists, rating)
VALUES
    (13, 41, 16, 90, 2, 1, 9.50),
    (13, 50, 15, 90, 1, 0, 8.20),
    (13, 42, 12, 90, 1, 0, 8.00),
    (14, 43, 14, 90, 1, 0, 8.40),
    (15, 43, 14, 90, 1, 1, 8.80),
    (15, 42, 12, 90, 1, 0, 8.30),
    (15, 25, 14, 90, 0, 1, 7.90),
    (16, 16, 11, 90, 1, 0, 7.80),
    (16, 44, 13, 90, 1, 0, 8.10)
ON CONFLICT (match_id, player_id) DO NOTHING;
