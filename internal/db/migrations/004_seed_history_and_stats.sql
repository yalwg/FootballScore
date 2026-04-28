INSERT INTO championships (id, name, season)
VALUES
    (3, 'La Liga', '2024/2025'),
    (4, 'La Liga', '2023/2024'),
    (5, 'UEFA Champions League', '2025/2026')
ON CONFLICT (id) DO NOTHING;

INSERT INTO championship_results (championship_id, season, team_id, position, points)
VALUES
    (2, '2025/2026', 4, 1, 88),
    (2, '2025/2026', 5, 2, 84),
    (3, '2024/2025', 4, 1, 90),
    (3, '2024/2025', 5, 2, 82),
    (4, '2023/2024', 4, 1, 95),
    (4, '2023/2024', 5, 2, 85)
ON CONFLICT (championship_id, season, team_id) DO NOTHING;

INSERT INTO match_player_stats (match_id, player_id, team_id, minutes_played, goals, assists, rating)
VALUES
    (1, 1, 1, 90, 2, 0, 8.90),
    (1, 2, 2, 90, 1, 0, 7.60),
    (2, 1, 1, 90, 1, 0, 7.80),
    (2, 3, 3, 90, 1, 0, 7.70),
    (3, 2, 2, 90, 1, 1, 8.40),
    (4, 4, 4, 90, 1, 1, 8.20),
    (4, 5, 5, 90, 1, 0, 7.90)
ON CONFLICT (match_id, player_id) DO NOTHING;
