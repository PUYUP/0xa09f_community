-- +goose Up
-- Documents of an item: a service manual, a schematic, a datasheet. Either
-- an uploaded PDF (file_key) or a link (url). For the workshop's members
-- only: manuals are often someone else's copyright.
CREATE TABLE asset_documents (
    id         BIGSERIAL PRIMARY KEY,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    title      TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    url        TEXT CHECK (char_length(url) <= 2000),
    file_key   TEXT,
    file_size  BIGINT,
    created_by BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT file_or_link CHECK ((url IS NULL) <> (file_key IS NULL))
);
CREATE INDEX asset_documents_asset_idx ON asset_documents (asset_id, created_at, id);

-- +goose Down
DROP TABLE asset_documents;
