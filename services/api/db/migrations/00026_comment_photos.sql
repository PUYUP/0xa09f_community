-- +goose Up
-- Photos in comments (up to 4): processed like logbook photos (resized, all
-- metadata such as GPS removed). asset_id lets the files go with the item.
CREATE TABLE comment_photos (
    id         BIGSERIAL PRIMARY KEY,
    comment_id BIGINT NOT NULL REFERENCES comments (id) ON DELETE CASCADE,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    thumb_key  TEXT NOT NULL,
    width      INT NOT NULL,
    height     INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX comment_photos_comment_idx ON comment_photos (comment_id, id);
CREATE INDEX comment_photos_asset_idx ON comment_photos (asset_id);

-- A comment may be photos alone: the API checks there is text or a photo.
ALTER TABLE comments DROP CONSTRAINT says_something;

-- +goose Down
ALTER TABLE comments ADD CONSTRAINT says_something CHECK (body <> '' OR deleted_at IS NOT NULL) NOT VALID;
DROP TABLE comment_photos;
