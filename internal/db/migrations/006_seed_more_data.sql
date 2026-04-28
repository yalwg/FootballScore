INSERT INTO championships (id, name)
VALUES
    (6, 'Serie A'),
    (7, 'Bundesliga')
ON CONFLICT (id) DO NOTHING;

INSERT INTO teams (id, name, short_name)
VALUES
    (6, 'Inter', 'INT'),
    (7, 'Juventus', 'JUV'),
    (8, 'Milan', 'MIL'),
    (9, 'Bayern Munich', 'BAY'),
    (10, 'Borussia Dortmund', 'BVB')
ON CONFLICT (id) DO NOTHING;

INSERT INTO players (id, full_name, position, appearances, goals, assists)
VALUES
    (6, 'Lautaro Martinez', 'FW', 32, 23, 6),
    (7, 'Dusan Vlahovic', 'FW', 31, 18, 4),
    (8, 'Rafael Leao', 'FW', 30, 14, 10),
    (9, 'Harry Kane', 'FW', 33, 29, 8),
    (10, 'Jamal Musiala', 'MF', 30, 11, 12),
    (11, 'Julian Brandt', 'MF', 31, 9, 11),
    (12, 'Vinicius Junior', 'FW', 29, 17, 9)
ON CONFLICT (id) DO NOTHING;

INSERT INTO championship_results (championship_id, season, team_id, position, points)
VALUES
    (1, '2025/2026', 1, 1, 87),
    (1, '2025/2026', 2, 2, 84),
    (1, '2025/2026', 3, 3, 79),
    (5, '2025/2026', 1, 3, 15),
    (5, '2025/2026', 2, 4, 13),
    (5, '2025/2026', 4, 1, 17),
    (5, '2025/2026', 5, 2, 16),
    (6, '2025/2026', 6, 1, 86),
    (6, '2025/2026', 7, 2, 80),
    (6, '2025/2026', 8, 3, 74),
    (7, '2025/2026', 9, 1, 85),
    (7, '2025/2026', 10, 2, 77)
ON CONFLICT (championship_id, season, team_id) DO NOTHING;

INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, season, date)
VALUES
    (5, 1, 1, 3, 3, 1, 'finished', '2025/2026', '2026-04-02'),
    (6, 1, 2, 1, 1, 2, 'finished', '2025/2026', '2026-04-10'),
    (7, 6, 6, 7, 2, 0, 'finished', '2025/2026', '2026-04-03'),
    (8, 6, 8, 6, 1, 2, 'finished', '2025/2026', '2026-04-11'),
    (9, 7, 9, 10, 3, 1, 'finished', '2025/2026', '2026-04-05'),
    (10, 7, 10, 9, 2, 2, 'finished', '2025/2026', '2026-04-12'),
    (11, 5, 4, 1, 2, 1, 'finished', '2025/2026', '2026-04-09'),
    (12, 5, 5, 2, 1, 1, 'finished', '2025/2026', '2026-04-16')
ON CONFLICT (id) DO NOTHING;

INSERT INTO match_player_stats (match_id, player_id, team_id, minutes_played, goals, assists, rating)
VALUES
    (5, 1, 1, 90, 2, 0, 8.70),
    (5, 3, 3, 90, 1, 0, 7.60),
    (6, 2, 2, 90, 1, 0, 7.80),
    (6, 1, 1, 90, 1, 0, 8.10),
    (7, 6, 6, 90, 1, 1, 8.40),
    (7, 7, 7, 90, 0, 0, 6.90),
    (8, 8, 8, 90, 1, 0, 7.50),
    (8, 6, 6, 90, 1, 0, 8.00),
    (9, 9, 9, 90, 2, 0, 9.00),
    (9, 11, 10, 90, 1, 0, 7.30),
    (10, 10, 9, 90, 1, 1, 8.20),
    (10, 11, 10, 90, 1, 1, 8.10),
    (11, 4, 4, 90, 1, 1, 8.30),
    (11, 12, 4, 90, 1, 0, 8.50),
    (11, 1, 1, 90, 1, 0, 7.70),
    (12, 5, 5, 90, 1, 0, 7.90),
    (12, 2, 2, 90, 1, 0, 7.80)
ON CONFLICT (match_id, player_id) DO NOTHING;
