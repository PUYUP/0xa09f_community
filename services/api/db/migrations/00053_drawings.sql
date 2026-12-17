-- Drawings: a sketch, or a photo drawn on (Excalidraw), kept as a photo (a
-- JPEG, shown wherever photos are) and, beside it, its scene to edit it
-- again: <photo key without .jpg>.excalidraw (imaging.SceneKey), removed with
-- the photo. scene: the photo has one.

-- +goose Up
ALTER TABLE media ADD COLUMN scene BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE media DROP COLUMN scene;
