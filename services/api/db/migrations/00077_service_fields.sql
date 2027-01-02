-- +goose Up

-- A service is for electronics, for vehicles, or for both, like everything else
-- in a workshop (00060). What is there already is for what its workshop does.
ALTER TABLE workshop_services ADD COLUMN field TEXT CHECK (field IN ('electronics', 'vehicle', 'both'));
UPDATE workshop_services s SET field = CASE WHEN cardinality(w.fields) > 1 THEN 'both' ELSE w.fields[1] END
FROM workshops w WHERE w.id = s.workshop_id;
ALTER TABLE workshop_services ALTER COLUMN field SET NOT NULL;

-- The trades of a vehicle: kinds of service only vehicles have.
ALTER TABLE workshop_services DROP CONSTRAINT workshop_services_category_check;
ALTER TABLE workshop_services
    ADD CONSTRAINT workshop_services_category_check CHECK (category IN (
        'calibration', 'repair', 'restoration', 'testing', 'modification', 'other',
        'bodywork', 'paint', 'engine', 'electrical', 'upholstery', 'machining')),
    ADD CONSTRAINT service_of_a_vehicle CHECK (field = 'vehicle' OR category NOT IN ('bodywork', 'paint', 'engine', 'electrical', 'upholstery', 'machining'));

-- A repair is done under a service of its own field.
-- +goose StatementBegin
CREATE FUNCTION service_fits() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_TABLE_NAME = 'assets' THEN
        IF EXISTS (SELECT 1 FROM workshop_services s WHERE s.id = NEW.service_id AND NOT fields_match(NEW.field, s.field)) THEN
            RAISE EXCEPTION 'marked % and under a service of another field', NEW.field
                USING ERRCODE = 'check_violation', CONSTRAINT = 'service_fits';
        END IF;
    ELSIF EXISTS (SELECT 1 FROM assets a WHERE a.service_id = NEW.id AND NOT fields_match(a.field, NEW.field)) THEN
        RAISE EXCEPTION 'has repairs that are not marked %', NEW.field
            USING ERRCODE = 'check_violation', CONSTRAINT = 'service_fits';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER FUNCTION service_fits() SET search_path FROM CURRENT;
CREATE TRIGGER service_fits BEFORE INSERT OR UPDATE OF service_id, field ON assets FOR EACH ROW
    WHEN (NEW.service_id IS NOT NULL) EXECUTE FUNCTION service_fits();
CREATE TRIGGER service_fits BEFORE UPDATE OF field ON workshop_services FOR EACH ROW
    WHEN (NEW.field IS DISTINCT FROM OLD.field) EXECUTE FUNCTION service_fits();

-- +goose Down
DROP TRIGGER service_fits ON workshop_services;
DROP TRIGGER service_fits ON assets;
DROP FUNCTION service_fits();
UPDATE workshop_services SET category = 'other' WHERE category IN ('bodywork', 'paint', 'engine', 'electrical', 'upholstery', 'machining');
ALTER TABLE workshop_services DROP CONSTRAINT service_of_a_vehicle, DROP CONSTRAINT workshop_services_category_check, DROP COLUMN field;
ALTER TABLE workshop_services ADD CONSTRAINT workshop_services_category_check
    CHECK (category IN ('calibration', 'repair', 'restoration', 'testing', 'modification', 'other'));
