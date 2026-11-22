DROP INDEX quotes_unreleased_idx;

ALTER TABLE quotes DROP COLUMN released_at;
