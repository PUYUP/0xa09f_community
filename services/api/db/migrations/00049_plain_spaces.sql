-- +goose Up
-- Non-breaking spaces (&nbsp; between every word of text pasted into the rich
-- editor) become ordinary spaces: they kept a paragraph on one line, broken
-- only at hyphens ("TR-" / "123"), and leaked into page titles. The API now
-- does this when text is saved (plainSpaces); this fixes what is stored.
UPDATE posts SET caption = regexp_replace(caption, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE caption ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE asset_log_entries SET body = regexp_replace(body, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE body ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE comments SET body = regexp_replace(body, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE body ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE assets SET notes = regexp_replace(notes, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE notes ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE log_drafts SET body = regexp_replace(body, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE body ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE log_draft_notes SET body = regexp_replace(body, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE body ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE media SET caption = regexp_replace(caption, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE caption ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE messages SET body = regexp_replace(body, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE body ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));
UPDATE workshop_services SET description = regexp_replace(description, '&nbsp;|&#160;|&#x0*a0;|' || chr(160), ' ', 'gi') WHERE description ~* ('&nbsp;|&#160;|&#x0*a0;|' || chr(160));

-- +goose Down
-- Nothing to undo: the spaces were never meant to be non-breaking.
SELECT 1;
