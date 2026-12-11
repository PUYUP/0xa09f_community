-- +goose Up
-- Undo the email-based handles of the old 00008 (development databases
-- only): a handle that is the email's local part ("hellopuyup", or with
-- "_1234") goes back to a random one, and the first workshop named after it
-- ("hellopuyup Workshops") gets a random name ("Jupiter 293 Workshops"),
-- like new members get in internal/httpapi/starter_names.go.
-- +goose StatementBegin
DO $$
DECLARE
  rec RECORD;
  base TEXT;
  words TEXT[] := ARRAY['Andromeda','Antares','Aquila','Arcturus','Atlas','Aurora','Betelgeuse','Callisto',
    'Capella','Cassiopeia','Ceres','Comet','Cygnus','Deneb','Draco','Europa','Ganymede','Halley','Hydra','Io',
    'Jupiter','Kepler','Lyra','Mars','Mercury','Neptune','Nova','Orion','Pegasus','Perseus','Phoenix','Pluto',
    'Polaris','Pulsar','Quasar','Rigel','Saturn','Sirius','Titan','Triton','Uranus','Vega','Venus','Zenith'];
  new_handle TEXT;
BEGIN
  FOR rec IN SELECT user_id, email, handle FROM profiles ORDER BY user_id LOOP
    base := lower(split_part(split_part(rec.email, '@', 1), '+', 1));
    base := rtrim(left(btrim(regexp_replace(base, '[^a-z0-9]+', '_', 'g'), '_'), 25), '_');
    CONTINUE WHEN base = '' OR NOT (rec.handle = base OR rec.handle ~ ('^' || base || '_[0-9]{4}$'));

    UPDATE workshops
    SET name = words[1 + floor(random() * array_length(words, 1))::int] || ' '
               || (100 + floor(random() * 900))::int || ' Workshops'
    WHERE created_by = rec.user_id AND name = rec.handle || ' Workshops';

    LOOP
      new_handle := 'user_' || substr(md5(random()::text || rec.user_id::text), 1, 8);
      EXIT WHEN NOT EXISTS (SELECT 1 FROM profiles WHERE handle = new_handle);
    END LOOP;
    UPDATE profiles SET handle = new_handle WHERE user_id = rec.user_id;
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Not reversed (the email-based handles must not come back).
SELECT 1;
