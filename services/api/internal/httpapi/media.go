package httpapi

import "a09f/api/internal/store"

// Files are rows of one table, media (photos, documents, logos). The
// queries that read an item's photos, an entry's photos, documents and
// working notes return the same columns whether they list or add, so each
// has one type here (the add queries' rows convert to it).
type (
	assetPhoto    = store.ListAssetPhotosRow
	assetDocument = store.ListAssetDocumentsRow
	logPhotoRow   = store.ListLogEntryPhotosRow
	draftNoteRow  = store.ListDraftNotesRow
)
