UPDATE matches
SET went_extra_time = TRUE,
    went_penalties = TRUE,
    home_penalty_score = 5,
    away_penalty_score = 4
WHERE id IN (303, 312)
  AND stage = 'playoff'
  AND home_score = away_score;

UPDATE matches
SET went_extra_time = TRUE,
    went_penalties = TRUE,
    home_penalty_score = 4,
    away_penalty_score = 2
WHERE id = 304
  AND stage = 'playoff'
  AND home_score = away_score;

UPDATE matches
SET went_extra_time = TRUE,
    went_penalties = TRUE,
    home_penalty_score = 4,
    away_penalty_score = 3
WHERE id = 453
  AND stage = 'playoff'
  AND home_score = away_score;
