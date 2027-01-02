package httpapi

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// Services: what a workshop offers to others (calibration, repair, ...).
// Seen by whoever may see the workshop, changed by its admins and owner.
// "Ask about this" sends a private message to the owner (messages.go).

// A service is for electronics, for vehicles or for both, and the repairs done
// under it are of its field (service_fits in the database).

// serviceCategories of either field, in the order the forms offer them;
// vehicles have more (vehicle_services.go).
var serviceCategories = []string{"calibration", "repair", "restoration", "testing", "modification", "other"}

func knownServiceCategory(c string) bool { return slices.Contains(serviceCategoriesFor(""), c) }

const (
	maxServiceName        = 80
	maxServiceDescription = 2000
	maxServicePrice       = 80
	maxServicesPerShop    = 50
)

type serviceResponse struct {
	ID          int64     `json:"id"`
	Field       string    `json:"field"` // electronics, vehicle or both
	Category    string    `json:"category"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       string    `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// Repairs done under it (the list only): how many, and how many are done.
	Repairs int32 `json:"repairs"`
	Done    int32 `json:"done"`
}

func toServiceResponse(s store.WorkshopService) serviceResponse {
	return serviceResponse{
		ID: s.ID, Field: s.Field, Category: s.Category, Name: s.Name, Description: s.Description, Price: s.Price,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}

type serviceInput struct {
	// electronics, vehicle or both; "" in a workshop that does one of them.
	Field       string `json:"field"`
	Category    string `json:"category"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       string `json:"price"`
}

// clean trims the input and returns the field at fault and why ("" if fine);
// shop is what its workshop works on.
func (in *serviceInput) clean(shop []string) (field, msg string) {
	in.Category = strings.TrimSpace(in.Category)
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(plainSpaces(strings.ReplaceAll(in.Description, "\r\n", "\n")))
	in.Price = strings.TrimSpace(in.Price)
	switch {
	case !knownServiceCategory(in.Category):
		return "category", "Choose what kind of service this is."
	case slices.Contains(vehicleServiceCategories, in.Category):
		in.Field = fieldVehicle
	}
	if in.Field, msg = fieldOf(in.Field, "", shop); msg != "" {
		return "field", msg
	}
	switch {
	case in.Name == "":
		return "name", "Please give the service a name."
	case len([]rune(in.Name)) > maxServiceName:
		return "name", fmt.Sprintf("The name can be at most %d characters.", maxServiceName)
	case len([]rune(in.Description)) > maxServiceDescription:
		return "description", fmt.Sprintf("The description can be at most %d characters.", maxServiceDescription)
	case len([]rune(in.Price)) > maxServicePrice:
		return "price", fmt.Sprintf("The price can be at most %d characters.", maxServicePrice)
	}
	return "", ""
}

func bindServiceInput(c *gin.Context, shop []string) (serviceInput, bool) {
	var in serviceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return in, false
	}
	if field, msg := in.clean(shop); msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": field, "message": msg})
		return in, false
	}
	return in, true
}

// loadService resolves :sid and its workshop for the caller. Services of a
// workshop the caller may not see answer 404, like the workshop.
func (s *Server) loadService(c *gin.Context) (store.WorkshopService, workshopCtx, bool) {
	id, err := strconv.ParseInt(c.Param("sid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Service not found.")
		return store.WorkshopService{}, workshopCtx{}, false
	}
	return s.loadServiceID(c, id)
}

// loadServiceID is loadService for an id from elsewhere (a message's body).
func (s *Server) loadServiceID(c *gin.Context, id int64) (store.WorkshopService, workshopCtx, bool) {
	ctx := c.Request.Context()
	notFound := func() (store.WorkshopService, workshopCtx, bool) {
		apiError(c, http.StatusNotFound, "not_found", "Service not found.")
		return store.WorkshopService{}, workshopCtx{}, false
	}
	svc, err := s.q.GetWorkshopService(ctx, id)
	if isNotFound(err) {
		return notFound()
	}
	if err != nil {
		internalError(c, err)
		return svc, workshopCtx{}, false
	}
	w, err := s.q.GetWorkshopByID(ctx, svc.WorkshopID)
	if err != nil {
		internalError(c, err)
		return svc, workshopCtx{}, false
	}
	p, signedIn := authn.FromContext(c)
	var role workshop.Role
	if signedIn {
		r, err := s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return svc, workshopCtx{}, false
		}
		role = workshop.Role(r)
	}
	if !workshop.CanView(workshop.Visibility(w.Visibility), role, signedIn) {
		return notFound()
	}
	return svc, workshopCtx{w: w, role: role, user: p}, true
}

// GET /v1/workshops/:slug/services
func (s *Server) listWorkshopServices(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	rows, err := s.q.ListWorkshopServices(c.Request.Context(), wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	counts, err := s.q.WorkshopServiceRepairCounts(c.Request.Context(), store.WorkshopServiceRepairCountsParams{WorkshopID: wc.w.ID, Members: wc.role.Valid()})
	if err != nil {
		internalError(c, err)
		return
	}
	byService := map[int64]store.WorkshopServiceRepairCountsRow{}
	for _, n := range counts {
		byService[n.ServiceID] = n
	}
	out := make([]serviceResponse, 0, len(rows))
	for _, r := range rows {
		resp := toServiceResponse(r)
		resp.Repairs, resp.Done = byService[r.ID].Repairs, byService[r.ID].Done
		out = append(out, resp)
	}
	c.JSON(http.StatusOK, gin.H{"services": out, "categories": serviceCategoriesFor(onlyField(wc.w.Fields))})
}

// POST /v1/workshops/:slug/services (admin+)
func (s *Server) createWorkshopService(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	in, ok := bindServiceInput(c, wc.w.Fields)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	n, err := s.q.CountWorkshopServices(ctx, wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	if n >= maxServicesPerShop {
		apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("A workshop can list at most %d services.", maxServicesPerShop))
		return
	}
	svc, err := s.q.CreateWorkshopService(ctx, store.CreateWorkshopServiceParams{
		WorkshopID: wc.w.ID, Field: in.Field, Category: in.Category, Name: in.Name, Description: in.Description, Price: in.Price,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toServiceResponse(svc))
}

// GET /v1/services/:sid: one service with its workshop (for "Ask about this").
func (s *Server) getWorkshopService(c *gin.Context) {
	svc, wc, ok := s.loadService(c)
	if !ok {
		return
	}
	w := s.toWorkshopResponse(wc.w, wc.role)
	// Who the question goes to.
	if owner, err := s.q.GetWorkshopOwnerName(c.Request.Context(), wc.w.ID); err == nil {
		w.OwnerName = notify.DisplayName(owner.DisplayName, owner.Handle)
		w.OwnerHandle = owner.Handle
	} else if !isNotFound(err) {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"service": toServiceResponse(svc), "workshop": w})
}

// PATCH /v1/services/:sid (admin+ of its workshop)
func (s *Server) updateWorkshopService(c *gin.Context) {
	svc, wc, ok := s.loadService(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	in := serviceInput{Field: svc.Field, Category: svc.Category, Name: svc.Name, Description: svc.Description, Price: svc.Price}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if field, msg := in.clean(wc.w.Fields); msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": field, "message": msg})
		return
	}
	updated, err := s.q.UpdateWorkshopService(c.Request.Context(), store.UpdateWorkshopServiceParams{
		ID: svc.ID, Field: in.Field, Category: in.Category, Name: in.Name, Description: in.Description, Price: in.Price,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, toServiceResponse(updated))
}

// DELETE /v1/services/:sid (admin+ of its workshop). Messages sent about it
// stay; they no longer name it.
func (s *Server) deleteWorkshopService(c *gin.Context) {
	svc, wc, ok := s.loadService(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	if err := s.q.DeleteWorkshopService(c.Request.Context(), svc.ID); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /v1/services/:sid/move {"direction": "up"|"down"} (admin+): one place
// earlier or later in the workshop's list.
func (s *Server) moveWorkshopService(c *gin.Context) {
	svc, wc, ok := s.loadService(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	var in struct {
		Direction string `json:"direction"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || (in.Direction != "up" && in.Direction != "down") {
		apiError(c, http.StatusBadRequest, "invalid", `Direction must be "up" or "down".`)
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		ids, err := q.LockWorkshopServices(ctx, svc.WorkshopID)
		if err != nil {
			return err
		}
		for i, id := range ids {
			if id != svc.ID {
				continue
			}
			j := i - 1
			if in.Direction == "down" {
				j = i + 1
			}
			if j >= 0 && j < len(ids) {
				ids[i], ids[j] = ids[j], ids[i]
			}
			break
		}
		// Positions 1..n, so ties from the past cannot keep two in place.
		for i, id := range ids {
			if err := q.SetWorkshopServicePosition(ctx, store.SetWorkshopServicePositionParams{ID: id, Position: int32(i + 1)}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
