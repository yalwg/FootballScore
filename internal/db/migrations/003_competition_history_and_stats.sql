CREATE TABLE IF NOT EXISTS championship_results (
    championship_id INT NOT NULL REFERENCES championships(id) ON DELETE CASCADE,
    season TEXT NOT NULL,
    team_id INT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    position INT NOT NULL,
    points INT NOT NULL DEFAULT 0,
    PRIMARY KEY (championship_id, season, team_id)
);

CREATE TABLE IF NOT EXISTS match_player_stats (
    match_id INT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    player_id INT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    team_id INT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    minutes_played INT NOT NULL DEFAULT 0,
    goals INT NOT NULL DEFAULT 0,
    assists INT NOT NULL DEFAULT 0,
    rating NUMERIC(3,2) NOT NULL DEFAULT 0,
    PRIMARY KEY (match_id, player_id)
);

CREATE INDEX IF NOT EXISTS idx_championship_results_lookup ON championship_results (championship_id, season, position);
CREATE INDEX IF NOT EXISTS idx_match_player_stats_match ON match_player_stats (match_id);
