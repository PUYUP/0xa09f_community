-- +goose Up
-- Intentionally empty. This briefly turned starting handles into the part of
-- the email before the @, which tells everyone the address; that was dropped
-- before release. Databases that ran the old version are put back by 00009.
SELECT 1;

-- +goose Down
SELECT 1;
