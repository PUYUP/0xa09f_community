package httpapi

// Brands and their models, to browse the repairs by: /models lists the brands
// (and the models repaired most), /models/philips a brand's models. Only what
// the viewer may look at; electronics and vehicles apart.

import (
	"cmp"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

const (
	maxBrandModels = 1000
	topModels      = 12
)

type brandSummary struct {
	Brand     string    `json:"brand"`
	BrandKey  string    `json:"brand_key"`
	Models    int32     `json:"models"`
	Repairs   int32     `json:"repairs"`
	Projects  int32     `json:"projects"`
	UpdatedAt time.Time `json:"updated_at"`
}

type modelSummary struct {
	Brand         string    `json:"brand"`
	Model         string    `json:"model"`
	BrandKey      string    `json:"brand_key"`
	ModelKey      string    `json:"model_key"`
	Field         string    `json:"field"`
	Repairs       int32     `json:"repairs"`
	Projects      int32     `json:"projects"` // built on one (vehicles)
	Fixed         int32     `json:"fixed"`
	Tools         int32     `json:"tools"`
	Generations   int32     `json:"generations,omitempty"` // a vehicle's
	UpdatedAt     time.Time `json:"updated_at"`
	CoverThumbURL *string   `json:"cover_thumb_url"`
}

func (s *Server) listModels(c *gin.Context, brandKey, field string, most int32) ([]modelSummary, error) {
	viewer, _ := authn.FromContext(c)
	rows, err := s.q.ListModels(c.Request.Context(), store.ListModelsParams{BrandKey: brandKey, MaxRows: most, Field: field, Viewer: viewer.UserID})
	if err != nil {
		return nil, err
	}
	out := make([]modelSummary, 0, len(rows))
	for _, r := range rows {
		m := modelSummary{Brand: r.Brand, Model: r.Model, BrandKey: r.BrandKey, ModelKey: r.ModelKey, Field: field, Repairs: r.Repairs, Projects: r.Projects, Fixed: r.Fixed, Tools: r.Tools, Generations: r.Generations, UpdatedAt: r.UpdatedAt}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			m.CoverThumbURL = &u
		}
		out = append(out, m)
	}
	return out, nil
}

// GET /v1/models?field=vehicle: the brands, by name, and the models repaired most
func (s *Server) listBrands(c *gin.Context) {
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	field = cmp.Or(field, fieldElectronics)
	viewer, _ := authn.FromContext(c)
	rows, err := s.q.ListBrands(c.Request.Context(), store.ListBrandsParams{Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	top, err := s.listModels(c, "", field, topModels)
	if err != nil {
		internalError(c, err)
		return
	}
	brands := make([]brandSummary, 0, len(rows))
	for _, r := range rows {
		brands = append(brands, brandSummary{Brand: r.Brand, BrandKey: r.BrandKey, Models: r.Models, Repairs: r.Repairs, Projects: r.Projects, UpdatedAt: r.UpdatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"field": field, "brands": brands, "top": top})
}

// GET /v1/models/:brand?field=vehicle
func (s *Server) getBrand(c *gin.Context) {
	key := modelKey(c.Param("brand"))
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	field = cmp.Or(field, fieldElectronics)
	var models []modelSummary
	if modelKeyPattern.MatchString(key) {
		var err error
		if models, err = s.listModels(c, key, field, maxBrandModels); err != nil {
			internalError(c, err)
			return
		}
	}
	if len(models) == 0 {
		apiError(c, http.StatusNotFound, "not_found", "No repairs of that brand yet.")
		return
	}
	// The brand is spelled as with the model repaired most.
	most, name := int32(-1), ""
	var repairs, projects, fixed, tools int32
	updated := time.Time{}
	for _, m := range models {
		if n := m.Repairs + m.Projects + m.Tools; n > most {
			most, name = n, m.Brand
		}
		repairs, projects, fixed, tools = repairs+m.Repairs, projects+m.Projects, fixed+m.Fixed, tools+m.Tools
		if m.UpdatedAt.After(updated) {
			updated = m.UpdatedAt
		}
	}
	c.JSON(http.StatusOK, gin.H{"brand": name, "brand_key": key, "field": field, "models": models, "repairs": repairs, "projects": projects, "fixed": fixed, "tools": tools, "updated_at": updated})
}
