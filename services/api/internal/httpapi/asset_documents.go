package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// Documents of an item (service manual, schematic, datasheet): an uploaded
// PDF or a link. The workshop's members see them; those who can edit the
// item add and remove them. Manuals are often someone else's copyright, so
// documents are never shown to visitors.

const (
	maxDocumentBytes    = 50 << 20
	maxDocumentsPerItem = 20
)

type documentResponse struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`            // the link, or the file's address
	IsFile    bool      `json:"is_file"`        // an uploaded PDF
	Size      int64     `json:"size,omitempty"` // bytes, files only
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) toDocumentResponse(d assetDocument) documentResponse {
	r := documentResponse{ID: d.ID, Title: d.Title, CreatedAt: d.CreatedAt}
	if d.FileKey.Valid {
		r.URL, r.IsFile, r.Size = s.store.URL(d.FileKey.String), true, d.FileSize.Int64
	} else {
		r.URL = d.Url.String
	}
	return r
}

// canSeeDocuments: the workshop's people, or the maker of an item whose
// workshop is gone.
func (ac assetCtx) canSeeDocuments() bool { return ac.canSeeOwner }

func (s *Server) assetDocuments(c *gin.Context, ac assetCtx) ([]documentResponse, error) {
	docs, err := s.q.ListAssetDocuments(c.Request.Context(), ac.a.ID)
	if err != nil {
		return nil, err
	}
	out := make([]documentResponse, 0, len(docs))
	for _, d := range docs {
		out = append(out, s.toDocumentResponse(d))
	}
	return out, nil
}

func tmpAssetDocPrefix(assetID int64) string { return fmt.Sprintf("tmp/asset-doc/%d/", assetID) }

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// safeFileName keeps a recognisable, URL-safe file name ending in .pdf.
func safeFileName(name string) string {
	base := strings.TrimSuffix(path.Base(strings.ReplaceAll(name, `\`, "/")), path.Ext(name))
	base = strings.Trim(unsafeFileChars.ReplaceAllString(base, "-"), "-.")
	if r := []rune(base); len(r) > 80 {
		base = string(r[:80])
	}
	if base == "" {
		base = "document"
	}
	return base + ".pdf"
}

// cleanTitle: required, at most 200 characters.
func cleanTitle(t string) (string, string) {
	t = strings.Join(strings.Fields(t), " ")
	switch {
	case strings.ContainsRune(t, 0):
		return "", "The title contains characters that cannot be stored."
	case t == "":
		return "", "Give the document a title, for example \"Service manual\"."
	case len([]rune(t)) > 200:
		return "", "A title can be at most 200 characters."
	}
	return t, ""
}

// cleanLink accepts only http and https addresses.
func cleanLink(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(raw) > 2000 || u.User != nil {
		return "", "Enter a web address starting with https:// or http://."
	}
	return u.String(), ""
}

func (s *Server) documentRoomLeft(c *gin.Context, q *store.Queries, assetID int64) bool {
	n, err := q.CountAssetDocuments(c.Request.Context(), assetID)
	if err != nil {
		internalError(c, err)
		return false
	}
	if n >= maxDocumentsPerItem {
		apiError(c, http.StatusBadRequest, "too_many_documents", fmt.Sprintf("An item can have at most %d documents.", maxDocumentsPerItem))
		return false
	}
	return true
}

// POST /v1/assets/:id/documents/upload {size} -> a presigned PUT for one PDF
func (s *Server) presignAssetDocument(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	var in struct {
		Size int64 `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if in.Size <= 0 || in.Size > maxDocumentBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A document can be at most 50 MB.")
		return
	}
	if !s.documentRoomLeft(c, s.q, ac.a.ID) {
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpAssetDocPrefix(ac.a.ID)+randomHex(16), "application/pdf", in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, up)
}

// POST /v1/assets/:id/documents
//
//	{"title": "Service manual", "key": "tmp/asset-doc/<id>/<random>", "file_name": "manual.pdf"}
//	{"title": "Schematic on the maker's site", "url": "https://..."}
func (s *Server) addAssetDocument(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	var in struct {
		Title    string `json:"title"`
		URL      string `json:"url"`
		Key      string `json:"key"`
		FileName string `json:"file_name"`
	}
	if c.ShouldBindJSON(&in) != nil || (in.URL == "") == (in.Key == "") {
		apiError(c, http.StatusBadRequest, "invalid", "Send either an uploaded file or a link.")
		return
	}
	title, msg := cleanTitle(in.Title)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid_title", msg)
		return
	}
	ctx := c.Request.Context()
	params := store.AddAssetDocumentParams{AssetID: ac.a.ID, Title: title, CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}}
	var finalKey string
	if in.URL != "" {
		link, msg := cleanLink(in.URL)
		if msg != "" {
			apiError(c, http.StatusBadRequest, "invalid_url", msg)
			return
		}
		params.Url = pgtype.Text{String: link, Valid: true}
	} else {
		if !strings.HasPrefix(in.Key, tmpAssetDocPrefix(ac.a.ID)) || strings.Contains(in.Key, "..") || len(in.Key) > 200 {
			apiError(c, http.StatusBadRequest, "invalid_key", "Upload the document first.")
			return
		}
		defer s.deleteQuietly(in.Key)
		size, err := s.store.Size(ctx, in.Key)
		if err != nil {
			apiError(c, http.StatusBadRequest, "upload_missing", "The upload did not arrive. Please try again.")
			return
		}
		if size > maxDocumentBytes {
			apiError(c, http.StatusBadRequest, "too_large", "A document can be at most 50 MB.")
			return
		}
		head, err := s.store.Peek(ctx, in.Key, 1024)
		if err != nil {
			internalError(c, err)
			return
		}
		if !strings.Contains(string(head), "%PDF-") { // the PDF header sits within the first 1024 bytes
			apiError(c, http.StatusBadRequest, "not_a_pdf", "That file is not a PDF.")
			return
		}
		finalKey = fmt.Sprintf("docs/%d/%s/%s", ac.a.ID, randomHex(8), safeFileName(in.FileName))
		if err := s.store.Copy(ctx, in.Key, finalKey, "application/pdf"); err != nil {
			internalError(c, err)
			return
		}
		params.FileKey = pgtype.Text{String: finalKey, Valid: true}
		params.FileSize = pgtype.Int8{Int64: size, Valid: true}
	}
	var d assetDocument
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // serialise the count check
			return err
		}
		if !s.documentRoomLeft(c, q, ac.a.ID) {
			return errHandled{}
		}
		added, err := q.AddAssetDocument(ctx, params)
		if err != nil {
			return err
		}
		d = assetDocument(added)
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if err != nil {
		if finalKey != "" {
			s.deleteQuietly(finalKey)
		}
		if _, handled := err.(errHandled); handled {
			return
		}
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, s.toDocumentResponse(d))
}

// DELETE /v1/assets/:id/documents/:doc_id (and its file)
func (s *Server) deleteAssetDocument(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	id, err := strconv.ParseInt(c.Param("doc_id"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Document not found.")
		return
	}
	key, err := s.q.DeleteAssetDocument(c.Request.Context(), store.DeleteAssetDocumentParams{ID: id, AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Document not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if key.Valid {
		s.deleteQuietly(key.String)
	}
	c.Status(http.StatusNoContent)
}
