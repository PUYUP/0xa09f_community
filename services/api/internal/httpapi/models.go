package httpapi

// Device models: the same brand and model across workshops, on one page
// (/models/philips/cd610): how many repairs and how many fixed, the faults
// found, the parts replaced and what healthy ones measure (model_knowledge.go),
// manuals on public websites, the problems people asked about, the repairs
// themselves and the latest logbook entries. Repairs (devices), tools and
// projects built on a vehicle; only what the viewer may look at. An item's page
// links to its model and says how many others there are. A vehicle's model has a
// page per generation (vehicle_models.go).

import (
	"cmp"
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

// modelKeyPattern: what the generated brand_key and model_key hold.
var modelKeyPattern = regexp.MustCompile(`^[\p{Ll}\p{Lo}\p{N}]{1,80}$`)

// modelKey is the API's own version of the database's key (for links made
// from a brand and model typed in).
func modelKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type modelRef struct {
	Brand         string `json:"brand"` // as typed on this item
	Model         string `json:"model"`
	Generation    string `json:"generation,omitempty"` // a vehicle's
	BrandKey      string `json:"brand_key"`
	ModelKey      string `json:"model_key"`
	GenerationKey string `json:"generation_key,omitempty"`
	// electronics or vehicle: a model belongs to one of them.
	Field  string `json:"field"`
	Others int32  `json:"others"` // others of it the viewer may see
}

// modelOf is a model as its page's address says it: keys (lower case, letters
// and digits), the field it belongs to, and a vehicle's generation ("": the
// model whatever its generation).
type modelOf struct {
	brand, model, generation string
	field                    string
}

// hasModel: what has a model page, given a brand and a model. Any other
// project is someone's own, not a model (the database's has_model).
func hasModel(field, kind string) bool {
	return kind == "device" || kind == "tool" || isVehicle(field, kind)
}

// withModel adds an item's model.
func (s *Server) withModel(ctx context.Context, r *assetResponse, ac assetCtx) error {
	a := ac.a
	if !hasModel(a.Field, a.Kind) || a.BrandKey.String == "" || a.ModelKey.String == "" || (ac.w != nil && ac.w.Demo) {
		return nil
	}
	field := a.Field
	if field == fieldBoth { // for either: its page is with electronics
		field = fieldElectronics
	}
	n, err := s.q.ModelOthers(ctx, store.ModelOthersParams{BrandKey: a.BrandKey, ModelKey: a.ModelKey, Generation: a.GenerationKey.String, Field: field, ID: a.ID, Viewer: ac.user.UserID})
	if err != nil {
		return err
	}
	r.ModelPage = &modelRef{Brand: a.Brand, Model: a.Model, BrandKey: a.BrandKey.String, ModelKey: a.ModelKey.String, GenerationKey: a.GenerationKey.String, Field: field, Others: n}
	if r.ModelPage.GenerationKey != "" {
		r.ModelPage.Generation = a.Generation
	}
	return nil
}

type modelItem struct {
	ID            int64        `json:"id"`
	Kind          string       `json:"kind"`
	Field         string       `json:"field"`
	VehicleType   string       `json:"vehicle_type,omitempty"`
	Name          string       `json:"name"`
	Year          int32        `json:"year,omitempty"`
	EngineCode    string       `json:"engine_code,omitempty"` // a vehicle's
	Status        string       `json:"status,omitempty"`
	Outcome       string       `json:"outcome,omitempty"`
	UpdatedAt     time.Time    `json:"updated_at"`
	CoverThumbURL *string      `json:"cover_thumb_url"`
	Workshop      feedWorkshop `json:"workshop"`
	LastEntry     string       `json:"last_entry,omitempty"`
	Entries       int32        `json:"entries"`
}

type modelProblem struct {
	ID      int64        `json:"id"`
	Note    string       `json:"note"`
	AskedAt time.Time    `json:"asked_at"`
	Open    bool         `json:"open"`
	URL     string       `json:"url"` // its thread
	Item    modelItemRef `json:"item"`
	Helped  *helpAnswer  `json:"helped,omitempty"`
}

type modelItemRef struct {
	ID          int64        `json:"id"`
	Kind        string       `json:"kind"`
	VehicleType string       `json:"vehicle_type,omitempty"`
	Name        string       `json:"name"`
	Workshop    feedWorkshop `json:"workshop"`
}

// modelLink is a manual or schematic on a public website.
type modelLink struct {
	Title string       `json:"title"`
	URL   string       `json:"url"`
	Item  modelItemRef `json:"item"` // whose repair it is from
}

type modelResponse struct {
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	BrandKey string `json:"brand_key"`
	ModelKey string `json:"model_key"`
	Field    string `json:"field"`
	// A vehicle's: which generation the page is about ("": it lists them all,
	// counts them all, and adds up only those that do not say), the years they
	// are from and their engines.
	Generation    string            `json:"generation,omitempty"`
	GenerationKey string            `json:"generation_key,omitempty"`
	Generations   []modelGeneration `json:"generations,omitempty"`
	YearFrom      int32             `json:"year_from,omitempty"`
	YearTo        int32             `json:"year_to,omitempty"`
	Engines       []modelEngine     `json:"engines,omitempty"`

	Repairs   int32          `json:"repairs"`
	Projects  int32          `json:"projects"` // built on one (vehicles)
	Fixed     int32          `json:"fixed"`
	NotFixed  int32          `json:"not_fixed"` // not repairable, or returned unrepaired
	Tools     int32          `json:"tools"`
	Workshops int32          `json:"workshops"`
	UpdatedAt time.Time      `json:"updated_at"`
	Problems  []modelProblem `json:"problems"`
	// Added up from the repairs (model_knowledge.go): what was wrong, what was
	// replaced (and how many repairs say so), what healthy ones measure.
	Faults    []modelFault       `json:"faults"`
	Parts     []modelPart        `json:"parts"`
	PartsFrom int                `json:"parts_from"`
	Readings  []modelSheet       `json:"readings"`
	Links     []modelLink        `json:"links"`
	Items     []modelItem        `json:"items"`
	Entries   []workshopLogEntry `json:"entries"`
	Follow    *followState       `json:"follow"`
}

// modelParams is the model an address is about (no field asked: electronics);
// only a vehicle's has a generation.
func modelParams(c *gin.Context) (modelOf, bool) {
	field, ok := fieldFilter(c)
	if !ok {
		return modelOf{}, false
	}
	of := modelOf{brand: modelKey(c.Param("brand")), model: modelKey(c.Param("model")), generation: modelKey(c.Query("generation")), field: cmp.Or(field, fieldElectronics)}
	if !modelKeyPattern.MatchString(of.brand) || !modelKeyPattern.MatchString(of.model) || (c.Query("generation") != "" && (of.field != fieldVehicle || !modelKeyPattern.MatchString(of.generation))) {
		apiError(c, http.StatusNotFound, "not_found", "No repairs of that model yet.")
		return modelOf{}, false
	}
	return of, true
}

// modelSummary counts a model's items: of its generation, or of any.
func (s *Server) modelSummary(ctx context.Context, of modelOf, viewer int64) (store.ModelSummaryRow, error) {
	return s.q.ModelSummary(ctx, store.ModelSummaryParams{BrandKey: pgText(of.brand), ModelKey: pgText(of.model), Generation: of.generation, AnyGeneration: of.generation == "", Field: of.field, Viewer: viewer})
}

// GET /v1/models/:brand/:model?field=vehicle&generation=e30
func (s *Server) getModel(c *gin.Context) {
	of, ok := modelParams(c)
	if !ok {
		return
	}
	viewer, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	b, m, gen, field := pgText(of.brand), pgText(of.model), of.generation, of.field
	sum, err := s.modelSummary(ctx, of, viewer.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	if sum.Items == 0 {
		apiError(c, http.StatusNotFound, "not_found", "No repairs of that model yet.")
		return
	}
	out := modelResponse{Brand: sum.Brand, Model: sum.Model, BrandKey: of.brand, ModelKey: of.model, GenerationKey: gen, Field: field, Repairs: sum.Repairs, Projects: sum.Projects, Fixed: sum.Fixed, NotFixed: sum.NotFixed,
		Tools: sum.Tools, Workshops: sum.Workshops, UpdatedAt: sum.UpdatedAt, Problems: []modelProblem{}, Items: []modelItem{}, Entries: []workshopLogEntry{}}

	if gen != "" {
		out.Generation = sum.Generation
	}
	if field == fieldVehicle {
		out.YearFrom, out.YearTo = sum.YearFrom, sum.YearTo
	}
	if err := s.withGenerations(ctx, &out, of, viewer.UserID); err != nil {
		internalError(c, err)
		return
	}
	if out.Follow, err = s.followed(ctx, viewer.UserID, followOf{model: of}); err != nil {
		internalError(c, err)
		return
	}

	faults, err := s.q.ModelFaults(ctx, store.ModelFaultsParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	parts, err := s.q.ModelParts(ctx, store.ModelPartsParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	readings, err := s.q.ModelReadings(ctx, store.ModelReadingsParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	links, err := s.q.ModelLinks(ctx, store.ModelLinksParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	out.Faults, out.Readings, out.Links = modelFaults(faults), modelReadings(readings), []modelLink{}
	out.Parts, out.PartsFrom = modelParts(parts)
	for _, l := range links {
		out.Links = append(out.Links, modelLink{Title: l.Title, URL: l.Url, Item: modelItemRef{ID: l.AssetID, Kind: l.AssetKind, VehicleType: l.VehicleType, Name: l.AssetName, Workshop: feedWorkshop{Slug: l.WorkshopSlug, Name: l.WorkshopName}}})
	}

	help, err := s.q.ModelHelp(ctx, store.ModelHelpParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	for _, h := range help {
		thread := "/w/" + h.WorkshopSlug + "/" + itemSection(h.AssetKind) + "/" + itoa64(h.AssetID) + "?tab=discussion"
		if h.CommentID != 0 {
			thread += "#comment-" + itoa64(h.CommentID)
		}
		out.Problems = append(out.Problems, modelProblem{
			ID: h.ID, Note: h.Note, AskedAt: h.AskedAt, Open: h.Open, URL: thread,
			Item:   modelItemRef{ID: h.AssetID, Kind: h.AssetKind, VehicleType: h.VehicleType, Name: h.AssetName, Workshop: feedWorkshop{Slug: h.WorkshopSlug, Name: h.WorkshopName}},
			Helped: helpAnswerOf(h.WorkshopSlug, h.AssetKind, h.AssetID, h.HelpedCommentID, h.HelpedEntryID, h.HelpedBody, h.HelperHandle, h.HelperName),
		})
	}

	items, err := s.q.ModelItems(ctx, store.ModelItemsParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	for _, it := range items {
		mi := modelItem{ID: it.ID, Kind: it.Kind, Field: it.Field, VehicleType: it.VehicleType, Name: it.Name, Year: it.Year, EngineCode: it.EngineCode, Status: it.Status, Outcome: it.Outcome, UpdatedAt: it.UpdatedAt,
			Workshop: feedWorkshop{Slug: it.WorkshopSlug, Name: it.WorkshopName}, LastEntry: excerpt(it.LastEntry, 200), Entries: it.Entries}
		if it.CoverThumbKey != "" {
			u := s.store.URL(it.CoverThumbKey)
			mi.CoverThumbURL = &u
		}
		out.Items = append(out.Items, mi)
	}

	rows, err := s.q.ModelEntries(ctx, store.ModelEntriesParams{BrandKey: b, ModelKey: m, Generation: gen, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	entries := make([]logEntryResponse, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		e := logEntryResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, By: byLabel(r.ByName, r.ByHandle)}
		if r.Status.Valid {
			e.Status = &r.Status.String
		}
		entries = append(entries, e)
		ids = append(ids, r.ID)
	}
	if err := s.decorateLog(c, entries, ids, false); err != nil {
		internalError(c, err)
		return
	}
	for i, r := range rows {
		we := workshopLogEntry{logEntryResponse: entries[i], AssetID: r.AssetID, AssetKind: r.AssetKind, AssetField: r.AssetField, VehicleType: r.VehicleType, AssetName: r.AssetName, AssetStatus: r.AssetStatus, WorkshopSlug: r.WorkshopSlug}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			we.CoverThumbURL = &u
		}
		out.Entries = append(out.Entries, we)
	}
	s.peopleJSON(c, http.StatusOK, out)
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }
