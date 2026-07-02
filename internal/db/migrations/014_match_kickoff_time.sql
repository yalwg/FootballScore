ALTER TABLE matches
    ADD COLUMN IF NOT EXISTS kickoff_time TIME NOT NULL DEFAULT TIME '20:00';

UPDATE matches SET kickoff_time = TIME '18:00' WHERE id IN (500, 502, 520, 522);
UPDATE matches SET kickoff_time = TIME '22:00' WHERE id IN (501, 503, 504, 505, 521, 523, 524, 525);
UPDATE matches SET kickoff_time = TIME '21:00' WHERE id = 526;
UPDATE matches SET kickoff_time = TIME '18:00' WHERE id = 506;
