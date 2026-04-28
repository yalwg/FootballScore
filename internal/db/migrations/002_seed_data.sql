INSERT INTO championships (id, name, season)
VALUES
    (1, 'Premier League', '2025/2026'),
    (2, 'La Liga', '2025/2026')
ON CONFLICT (id) DO NOTHING;

INSERT INTO teams (id, name, short_name, championship_id)
VALUES
    (1, 'Manchester City', 'MCI', 1),
    (2, 'Liverpool', 'LIV', 1),
    (3, 'Arsenal', 'ARS', 1),
    (4, 'Real Madrid', 'RMA', 2),
    (5, 'Barcelona', 'BAR', 2)
ON CONFLICT (id) DO NOTHING;

INSERT INTO players (id, full_name, position, team_id, appearances, goals, assists)
VALUES
    (1, 'Erling Haaland', 'FW', 1, 28, 24, 6),
    (2, 'Mohamed Salah', 'FW', 2, 27, 19, 11),
    (3, 'Bukayo Saka', 'FW', 3, 26, 13, 9),
    (4, 'Jude Bellingham', 'MF', 4, 25, 14, 8),
    (5, 'Robert Lewandowski', 'FW', 5, 24, 16, 4)
ON CONFLICT (id) DO NOTHING;

INSERT INTO matches (id, championship_id, home_team_id, away_team_id, home_score, away_score, status, match_time)
VALUES
    (1, 1, 1, 2, 2, 1, 'finished', '2026-03-11T19:45:00Z'),
    (2, 1, 3, 1, 1, 1, 'finished', '2026-03-17T17:30:00Z'),
    (3, 1, 2, 3, 3, 0, 'finished', '2026-03-24T20:00:00Z'),
    (4, 2, 4, 5, 2, 2, 'finished', '2026-03-15T19:00:00Z')
ON CONFLICT (id) DO NOTHING;
