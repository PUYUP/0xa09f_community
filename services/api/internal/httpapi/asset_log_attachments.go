package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/store"
)

// Logbook entry attachments: PDFs, text/log files, and diagnostic dumps or
// archives attached to an entry. Visible to whoever can see the entry.

const (
	maxLogAttachmentBytes  = 50 << 20
	maxAttachmentsPerEntry = 20
)

type logAttachment struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	Size int64  `json:"size"`
}

type storedAttachment struct {
	key  string
	name string
	size int64
}

type attachmentRule struct {
	contentType string
	inline      bool
	kind        string // "pdf", "text", "zip", "gzip", "bin"
}

var allowedAttachmentExts = map[string]attachmentRule{
	".pdf":       {contentType: "application/pdf", inline: true, kind: "pdf"},
	".txt":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".log":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".csv":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".tsv":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".md":        {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".json":      {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".xml":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".yaml":      {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".yml":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".ini":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".cfg":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".conf":      {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".diff":      {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".patch":     {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".hex":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".s19":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".ino":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".py":        {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".c":         {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".cpp":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".h":         {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".sh":        {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".sql":       {contentType: "text/plain; charset=utf-8", inline: true, kind: "text"},
	".zip":       {contentType: "application/zip", inline: false, kind: "zip"},
	".gz":        {contentType: "application/gzip", inline: false, kind: "gzip"},
	".tgz":       {contentType: "application/gzip", inline: false, kind: "gzip"},
	".bin":       {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".rom":       {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".eep":       {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".uf2":       {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".stl":       {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".step":      {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".stp":       {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".kicad_pcb": {contentType: "application/octet-stream", inline: false, kind: "bin"},
	".kicad_sch": {contentType: "application/octet-stream", inline: false, kind: "bin"},
}

func tmpLogAttachmentPrefix(assetID int64) string {
	return fmt.Sprintf("tmp/log-file/%d/", assetID)
}

func attachmentExt(name string) (string, attachmentRule, bool) {
	base := path.Base(strings.ReplaceAll(name, `\`, "/"))
	ext := strings.ToLower(path.Ext(base))
	rule, ok := allowedAttachmentExts[ext]
	return ext, rule, ok
}

func safeAttachmentStorageName(name, ext string) string {
	base := strings.TrimSuffix(path.Base(strings.ReplaceAll(name, `\`, "/")), path.Ext(name))
	base = strings.Trim(unsafeFileChars.ReplaceAllString(base, "-"), "-.")
	if r := []rune(base); len(r) > 80 {
		base = string(r[:80])
	}
	if base == "" {
		base = "attachment"
	}
	return base + ext
}

func cleanAttachmentName(raw, ext string) string {
	name := path.Base(strings.ReplaceAll(raw, `\`, "/"))
	name = strings.Join(strings.Fields(name), " ")
	name = strings.ReplaceAll(name, "\x00", "")
	if r := []rune(name); len(r) > 200 {
		name = string(r[:200])
	}
	if name == "" || name == "." || name == ".." {
		return "attachment" + ext
	}
	return name
}

func validAttachmentHead(rule attachmentRule, head []byte) bool {
	switch rule.kind {
	case "pdf":
		limit := min(len(head), 1024)
		return strings.Contains(string(head[:limit]), "%PDF-")
	case "text":
		return !bytes.ContainsRune(head, 0)
	case "zip":
		return len(head) >= 2 && head[0] == 'P' && head[1] == 'K'
	case "gzip":
		return len(head) >= 2 && head[0] == 0x1f && head[1] == 0x8b
	default:
		return true
	}
}

func (s *Server) toLogAttachment(a store.ListLogEntryAttachmentsRow) logAttachment {
	return logAttachment{ID: a.ID, Name: a.Name, URL: s.store.URL(a.Key), Size: a.Size}
}

// POST /v1/assets/:id/log/attachments/upload {file_name, size} -> a presigned PUT
func (s *Server) presignLogAttachment(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	var in struct {
		FileName string `json:"file_name"`
		Size     int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if _, _, ok := attachmentExt(in.FileName); !ok {
		apiError(c, http.StatusBadRequest, "invalid_type", "Unsupported file type. Upload a PDF, text/log file, or archive.")
		return
	}
	if in.Size <= 0 || in.Size > maxLogAttachmentBytes {
		apiError(c, http.StatusBadRequest, "too_large", "An attachment can be at most 50 MB.")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpLogAttachmentPrefix(ac.a.ID)+randomHex(16), "application/octet-stream", in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, up)
}

func (s *Server) storeLogAttachments(c *gin.Context, assetID int64, keys, names []string) ([]storedAttachment, bool) {
	if len(keys) == 0 {
		return nil, true
	}
	if len(names) != len(keys) {
		apiError(c, http.StatusBadRequest, "invalid", "Each attachment needs a file name.")
		return nil, false
	}
	ctx := c.Request.Context()
	prefix := tmpLogAttachmentPrefix(assetID)
	out := make([]storedAttachment, 0, len(keys))
	cleanup := func() {
		for _, a := range out {
			s.deleteQuietly(a.key)
		}
	}
	for i, k := range keys {
		if !strings.HasPrefix(k, prefix) || strings.Contains(k, "..") || len(k) > 200 {
			cleanup()
			apiError(c, http.StatusBadRequest, "invalid_key", "Upload the attachment first.")
			return nil, false
		}
		defer s.deleteQuietly(k)

		ext, rule, ok := attachmentExt(names[i])
		if !ok {
			cleanup()
			apiError(c, http.StatusBadRequest, "invalid_type", "Unsupported file type. Upload a PDF, text/log file, or archive.")
			return nil, false
		}
		size, err := s.store.Size(ctx, k)
		if err != nil {
			cleanup()
			apiError(c, http.StatusBadRequest, "upload_missing", "The upload did not arrive. Please try again.")
			return nil, false
		}
		if size <= 0 || size > maxLogAttachmentBytes {
			cleanup()
			apiError(c, http.StatusBadRequest, "too_large", "An attachment can be at most 50 MB.")
			return nil, false
		}
		head, err := s.store.Peek(ctx, k, 4096)
		if err != nil {
			cleanup()
			internalError(c, err)
			return nil, false
		}
		if !validAttachmentHead(rule, head) {
			cleanup()
			apiError(c, http.StatusBadRequest, "invalid_file", fmt.Sprintf("That file does not look like a valid %s file.", strings.TrimPrefix(ext, ".")))
			return nil, false
		}

		safeName := safeAttachmentStorageName(names[i], ext)
		finalKey := fmt.Sprintf("log-files/%d/%s/%s", assetID, randomHex(8), safeName)
		disposition := ""
		if !rule.inline {
			disposition = fmt.Sprintf(`attachment; filename="%s"`, safeName)
		}
		if err := s.store.CopyWithDisposition(ctx, k, finalKey, rule.contentType, disposition); err != nil {
			cleanup()
			internalError(c, err)
			return nil, false
		}
		out = append(out, storedAttachment{
			key:  finalKey,
			name: cleanAttachmentName(names[i], ext),
			size: size,
		})
	}
	return out, true
}

// DELETE /v1/assets/:id/log/:entry_id/attachments/:attachment_id (its author or an admin)
func (s *Server) deleteLogAttachment(c *gin.Context) {
	_, e, ok := s.loadLogEntry(c)
	if !ok {
		return
	}
	aid, err := strconv.ParseInt(c.Param("attachment_id"), 10, 64)
	if err != nil || aid <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Attachment not found.")
		return
	}
	key, err := s.q.DeleteLogEntryAttachment(c.Request.Context(), store.DeleteLogEntryAttachmentParams{ID: aid, EntryID: e.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Attachment not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.deleteQuietly(key)
	c.Status(http.StatusNoContent)
}
