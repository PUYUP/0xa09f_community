-- +goose Up
-- A part of a vehicle that has a page of its own: its radio on the electronics
-- bench, its engine as a project. This is the one link across the two fields
-- of work (00060): both items keep their own mark, and the link carries both.
-- It stays when one of them is handed over; who sees it follows from who sees
-- the two items.
CREATE TABLE vehicle_pieces (
    asset_id      BIGINT PRIMARY KEY,                                     -- the piece: in one vehicle at a time
    field         TEXT NOT NULL,                                          -- its own: electronics or vehicle
    vehicle_id    BIGINT NOT NULL,
    vehicle_field TEXT NOT NULL DEFAULT 'vehicle' CONSTRAINT pieces_of_a_vehicle CHECK (vehicle_field = 'vehicle'),
    created_by    BIGINT REFERENCES profiles (user_id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT piece_not_of_itself CHECK (asset_id <> vehicle_id),
    CONSTRAINT vehicle_pieces_item_fkey FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT vehicle_pieces_vehicle_fkey FOREIGN KEY (vehicle_id, vehicle_field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX vehicle_pieces_vehicle_idx ON vehicle_pieces (vehicle_id, created_at);
CREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON vehicle_pieces FOR EACH ROW EXECUTE FUNCTION field_from_item();

-- Both are worked on (a repair or a project; a tool or a part in stock is
-- neither), and it goes one level deep: what is in a vehicle has nothing in it.
-- +goose StatementBegin
CREATE FUNCTION vehicle_piece_fits() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (SELECT count(*) FROM assets a WHERE a.id IN (NEW.asset_id, NEW.vehicle_id) AND a.kind IN ('device', 'project')) < 2 THEN
        RAISE EXCEPTION 'a piece and its vehicle are repairs or projects'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'piece_is_worked_on';
    END IF;
    IF EXISTS (SELECT 1 FROM vehicle_pieces p WHERE p.asset_id = NEW.vehicle_id OR p.vehicle_id = NEW.asset_id) THEN
        RAISE EXCEPTION 'a piece has no pieces'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'piece_has_no_pieces';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER FUNCTION vehicle_piece_fits() SET search_path FROM CURRENT;
CREATE TRIGGER vehicle_piece_fits BEFORE INSERT OR UPDATE OF asset_id, vehicle_id ON vehicle_pieces FOR EACH ROW EXECUTE FUNCTION vehicle_piece_fits();

-- +goose Down
DROP TABLE vehicle_pieces;
DROP FUNCTION vehicle_piece_fits();
