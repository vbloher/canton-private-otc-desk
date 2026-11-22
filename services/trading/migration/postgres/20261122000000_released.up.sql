ALTER TABLE quotes ADD COLUMN released_at TIMESTAMPTZ NULL;

UPDATE quotes SET released_at = now()
WHERE status IN ('expired', 'cancelled', 'lost', 'failed')
  AND valid_until <= now() - INTERVAL '30 minutes';

CREATE INDEX quotes_unreleased_idx ON quotes (valid_until)
    WHERE released_at IS NULL AND status IN ('expired', 'cancelled', 'lost', 'failed');
