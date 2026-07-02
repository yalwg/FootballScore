ALTER TABLE matches
    ADD COLUMN IF NOT EXISTS went_extra_time BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS went_penalties BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS home_penalty_score INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS away_penalty_score INT NOT NULL DEFAULT 0;

UPDATE matches
SET went_extra_time = TRUE
WHERE stage = 'playoff'
  AND status = 'finished'
  AND home_score = away_score
  AND went_extra_time = FALSE;
