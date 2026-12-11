-- +goose Up
-- Tools used in a logbook entry ("Fluke 87V", "Tektronix 2465B"): the entry
-- lists them and each tool keeps a history of the jobs it was used on. No
-- number and no stock: a tool is not used up. Seen by whoever sees the entry.
CREATE TABLE asset_log_tools (
    id         BIGSERIAL PRIMARY KEY,
    entry_id   BIGINT NOT NULL REFERENCES asset_log_entries (id) ON DELETE CASCADE,
    asset_id   BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE, -- the item the entry is about
    tool_id    BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (entry_id, tool_id),
    CONSTRAINT not_itself CHECK (tool_id <> asset_id)
);
CREATE INDEX asset_log_tools_tool_idx ON asset_log_tools (tool_id, id);

-- +goose Down
DROP TABLE asset_log_tools;
