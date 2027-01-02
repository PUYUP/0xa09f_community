package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/imaging"
	"a09f/api/internal/qty"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// A workshop's items ("assets" in the code; Repairs, Projects, Tools and
// Parts on the site): devices being repaired, things being built, tools and
// instruments, and parts in stock.
//
// Who may do what (on top of being able to see the workshop):
//   - devices and tools: everyone who can see the workshop;
//   - parts: members only, even in a public workshop (stock is private);
//   - add, edit, photos, stock: members and up (EditContent);
//   - delete: admins and the owner, or the member who added it;
//   - an asset whose workshop was deleted: only the person who added it.

const (
	assetsPerPage     = 24
	maxPhotosPerAsset = 20
	maxStockQuantity  = 1_000_000
)

var assetKinds = map[string]bool{"device": true, "tool": true, "part": true, "project": true}
var deviceStatuses = map[string]bool{"received": true, "diagnosing": true, "waiting_parts": true, "in_repair": true, "testing": true, "done": true}

// projectStatuses: a build, from the idea to working ("waiting_parts" can
// come at any time, the parts often take a while).
var projectStatuses = map[string]bool{"idea": true, "waiting_parts": true, "breadboard": true, "building": true, "testing": true, "working": true}

// statusesFor is the statuses an item of this kind can have (none: no status).
func statusesFor(kind string) map[string]bool {
	switch kind {
	case "device":
		return deviceStatuses
	case "project":
		return projectStatuses
	}
	return nil
}

// hasStatus: devices (repair) and projects (build).
func hasStatus(kind string) bool { return kind == "device" || kind == "project" }

// The condition of one physical unit of a tool.
var unitConditions = map[string]bool{
	"working": true, "needs_calibration": true, "partly_working": true, "broken": true, "in_repair": true, "retired": true,
}

const maxUnitsPerTool = 50

// ---- input -------------------------------------------------------------------------

type assetInput struct {
	Kind string `json:"kind"`
	// electronics or vehicle; tools and parts may be for both (see fields.go).
	// Absent when adding: the workshop's only field; when editing: unchanged.
	Field string `json:"field"`
	vehicleInput
	// Vehicles, when adding: what the odometer showed (on the first entry).
	Odometer *odometerInput `json:"odometer"`
	// Only for the workshop's people, also where others may look at the
	// workshop (absent when editing: unchanged). Parts are so anyway.
	PeopleOnly bool    `json:"people_only"`
	Name       string  `json:"name"`
	Brand      string  `json:"brand"`
	Model      string  `json:"model"`
	Year       *int32  `json:"year"`
	Serial     string  `json:"serial"`
	Notes      string  `json:"notes"`
	Status     *string `json:"status"`
	// Parts: the starting stock (when adding), in what it is counted, what it
	// is, where it lies, the fewest to keep, and where it comes from.
	Quantity    *qty.Qty `json:"quantity"`
	Unit        string   `json:"unit"`
	PartNumber  string   `json:"part_number"`
	Spec        string   `json:"spec"`
	Equivalents string   `json:"equivalents"`
	Location    string   `json:"location"`
	MinStock    *qty.Qty `json:"min_stock"`
	Origin      string   `json:"origin"`
	// Tools, when adding: each physical unit (name, serial, condition)...
	UnitList []unitInput `json:"unit_list"`
	// ...or just how many identical units, and their condition.
	Units     *int32 `json:"units"`
	Condition string `json:"condition"`
	// Devices: whose it is (shown only to the workshop's people).
	Owner deviceOwner `json:"owner"`
	// Vehicles: plate, VIN and the like (also only for them; absent when
	// editing: unchanged).
	Identity vehicleIdentity `json:"identity"`
	// Repairs and projects, when adding: the text of the first logbook entry
	// (optional; the entry, with the starting status, is made either way).
	FirstEntry string `json:"first_entry"`
	// The day it began ("2019-04-27", in tz): its first entry's date; "" today.
	StartedOn string `json:"started_on"`
	TZ        string `json:"tz"`
	// Tags chosen on it ("tube", "amplifier"); absent when editing: unchanged.
	Tags *[]string `json:"tags"`
	// Repairs: the workshop's service it is done under (0: none; absent when
	// editing: unchanged).
	ServiceID *int64 `json:"service_id"`
	// Parts, when adding: what the starting stock cost, all together.
	Price *priceInput `json:"price"`
	// Repairs and projects: the vehicle it is a part of (0: none; absent when
	// editing: unchanged). See vehicle_pieces.go.
	VehicleID *int64 `json:"vehicle_id"`
}

// manualTags: the item's Tags as typed, cleaned (and a message for a bad one).
func (in *assetInput) manualTags() ([]tagRef, string) {
	if in.Tags == nil {
		return nil, ""
	}
	var out []tagRef
	seen := map[string]bool{}
	for _, raw := range *in.Tags {
		if strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "#")) == "" {
			continue
		}
		t, ok := normTag(raw)
		if !ok {
			return nil, "A tag is 2 to 40 letters, digits, - or _, with at least one letter: " + strings.TrimSpace(raw)
		}
		if !seen[t.Name] {
			seen[t.Name] = true
			out = append(out, t)
		}
	}
	if len(out) > maxManualTags {
		return nil, "An item can have at most 15 tags."
	}
	return out, ""
}

// deviceOwner is who a device under repair belongs to. Personal data: only
// the workshop's own people see it (see assetCtx.canSeeOwner).
type deviceOwner struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Contact string `json:"contact"`
}

// clean tidies the input for an asset of the given kind and returns a
// message for the first problem.
func (in *assetInput) clean(kind string, editing bool) string {
	in.Name = strings.TrimSpace(in.Name)
	in.Brand = strings.TrimSpace(in.Brand)
	in.Model = strings.TrimSpace(in.Model)
	in.Serial = strings.TrimSpace(in.Serial)
	in.Notes = strings.TrimSpace(plainSpaces(in.Notes))
	in.Owner.Name = strings.TrimSpace(in.Owner.Name)
	in.Owner.Address = strings.TrimSpace(in.Owner.Address)
	in.Owner.Contact = strings.TrimSpace(in.Owner.Contact)
	for _, v := range []string{in.Name, in.Brand, in.Model, in.Serial, in.Notes, in.Owner.Name, in.Owner.Address, in.Owner.Contact} {
		if strings.ContainsRune(v, 0) {
			return "The text contains characters that cannot be stored."
		}
	}
	switch {
	case !assetKinds[kind]:
		return "Choose a device, a tool or a part."
	case in.Name == "":
		return "Please give it a name."
	case len([]rune(in.Name)) > 120:
		return "The name can be at most 120 characters."
	case len([]rune(in.Brand)) > 80, len([]rune(in.Model)) > 80, len([]rune(in.Serial)) > 80:
		return "Brand, model and serial number can be at most 80 characters each."
	case len([]rune(in.Notes)) > 5000:
		return "The notes can be at most 5000 characters."
	case in.Year != nil && (*in.Year < 1800 || *in.Year > int32(time.Now().Year()+1)):
		return fmt.Sprintf("The year must be between 1800 and %d.", time.Now().Year()+1)
	}
	// Fields of one kind only.
	if hasStatus(kind) {
		if in.Status == nil || *in.Status == "" {
			first := map[string]string{"device": "received", "project": "idea"}[kind]
			in.Status = &first
		}
		if !statusesFor(kind)[*in.Status] {
			return "Choose a status."
		}
	} else {
		in.Status = nil
	}
	if kind == "device" {
		switch {
		case len([]rune(in.Owner.Name)) > 120:
			return "The owner's name can be at most 120 characters."
		case len([]rune(in.Owner.Address)) > 500:
			return "The owner's address can be at most 500 characters."
		case len([]rune(in.Owner.Contact)) > 200:
			return "The owner's contact can be at most 200 characters."
		}
	} else {
		in.Owner = deviceOwner{}
	}
	if kind == "tool" && len(in.UnitList) > 0 {
		if len(in.UnitList) > maxUnitsPerTool {
			return fmt.Sprintf("A tool can have 1 to %d units.", maxUnitsPerTool)
		}
		for i := range in.UnitList {
			if msg := in.UnitList[i].clean(); msg != "" {
				return fmt.Sprintf("Unit %d: %s", i+1, msg)
			}
		}
		n := int32(len(in.UnitList))
		in.Units = &n
	} else if kind == "tool" {
		if in.Units == nil || *in.Units == 0 {
			one := int32(1)
			in.Units = &one
		}
		if *in.Units < 1 || *in.Units > maxUnitsPerTool {
			return fmt.Sprintf("A tool can have 1 to %d units.", maxUnitsPerTool)
		}
		if in.Condition == "" {
			in.Condition = "working"
		}
		if !unitConditions[in.Condition] {
			return "Choose a condition."
		}
	} else {
		in.Units, in.UnitList = nil, nil
	}
	if kind == "part" {
		if in.Quantity == nil {
			in.Quantity = new(qty.Qty)
		}
		if *in.Quantity > maxStock || (!editing && *in.Quantity < 0) {
			return fmt.Sprintf("The quantity must be between 0 and %d.", maxStockQuantity)
		}
		if in.Price != nil {
			if msg := in.Price.clean(); msg != "" {
				return msg
			}
			if in.Price.Cost != nil && *in.Quantity == 0 {
				return "Say how many are in stock for that price, or leave the price empty."
			}
		}
		if in.Unit == "" {
			in.Unit = "pcs"
		}
		for _, v := range []*string{&in.PartNumber, &in.Spec, &in.Equivalents, &in.Location} {
			if *v = strings.Join(strings.Fields(*v), " "); strings.ContainsRune(*v, 0) {
				return "The text contains characters that cannot be stored."
			}
		}
		switch {
		case !qty.ValidUnit(in.Unit):
			return "Choose a unit."
		case len([]rune(in.PartNumber)) > 80:
			return "The part number can be at most 80 characters."
		case len([]rune(in.Spec)) > 300, len([]rune(in.Equivalents)) > 300:
			return "The specification and the equivalents can be at most 300 characters each."
		case len([]rune(in.Location)) > 120:
			return "Where it lies can be at most 120 characters."
		case in.MinStock != nil && (*in.MinStock < 0 || *in.MinStock > maxStock):
			return fmt.Sprintf("The minimum stock must be between 0 and %d.", maxStockQuantity)
		case in.Origin != "" && qty.Origins[in.Origin] == "":
			return "Choose where the part comes from."
		}
		if in.MinStock != nil && *in.MinStock == 0 { // none
			in.MinStock = nil
		}
	} else {
		in.Quantity, in.Price, in.MinStock = nil, nil, nil
		in.Unit, in.PartNumber, in.Spec, in.Equivalents, in.Location, in.Origin = "pcs", "", "", "", "", ""
	}
	return ""
}

func optInt4(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}

// text stores "" as nothing.
func text(v string) pgtype.Text { return pgtype.Text{String: v, Valid: v != ""} }

func optText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

// ---- output ------------------------------------------------------------------------

type assetPhotoResponse struct {
	ID       int64  `json:"id"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url"`
	Width    int32  `json:"width"`
	Height   int32  `json:"height"`
	Caption  string `json:"caption"` // optional; also the alt text
}

const maxCaption = 500

// cleanCaption tidies an optional photo caption ("" is fine). It may have
// several lines (forms send them as \r\n).
func cleanCaption(s string) (string, string) {
	s = strings.TrimSpace(plainSpaces(strings.ReplaceAll(s, "\r\n", "\n")))
	if len([]rune(s)) > maxCaption || strings.ContainsRune(s, 0) {
		return "", fmt.Sprintf("A caption can be at most %d characters.", maxCaption)
	}
	return s, ""
}

type unitResponse struct {
	ID            int64  `json:"id"`
	Label         string `json:"label"`
	Serial        string `json:"serial"`
	Condition     string `json:"condition"`
	ConditionNote string `json:"condition_note"`
	// Of its latest calibration (calibrations.go); state: overdue or soon.
	CalibratedOn     string `json:"calibrated_on,omitempty"`
	CalibrationDue   string `json:"calibration_due,omitempty"`
	CalibrationState string `json:"calibration_state,omitempty"`
}

func toUnitResponse(u store.AssetUnit) unitResponse {
	return unitResponse{ID: u.ID, Label: u.Label, Serial: u.Serial, Condition: u.Condition, ConditionNote: u.ConditionNote,
		CalibratedOn: dayText(u.CalibratedOn), CalibrationDue: dayText(u.CalibrationDue), CalibrationState: calibrationState(u.CalibrationDue, u.Condition, time.Now())}
}

type stockMovementResponse struct {
	ID         int64     `json:"id"`
	Delta      qty.Qty   `json:"delta"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
	By         string    `json:"by"`
	DeviceID   *int64    `json:"device_id,omitempty"` // used for this device
	DeviceName string    `json:"device_name,omitempty"`
	DeviceKind string    `json:"device_kind,omitempty"` // device or project
	// Parts added: what was paid for them all together, and where.
	Cost *money `json:"cost,omitempty"`
	Shop string `json:"shop,omitempty"`
	// Bought on this receipt: the price is changed there.
	ReceiptID *int64 `json:"receipt_id,omitempty"`
}

// partUsedResponse is one use of parts for a device, on the device's page.
type partUsedResponse struct {
	ID        int64     `json:"id"`
	PartID    int64     `json:"part_id"`
	PartName  string    `json:"part_name"`
	Quantity  qty.Qty   `json:"quantity"`
	Unit      string    `json:"unit"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
	By        string    `json:"by"`
	Cost      *money    `json:"cost,omitempty"` // of these pieces, by what had been paid by then
}

type assetResponse struct {
	ID            int64    `json:"id"`
	Kind          string   `json:"kind"`
	Field         string   `json:"field"` // electronics, vehicle or (tools, parts) both
	Name          string   `json:"name"`
	Brand         string   `json:"brand"`
	Model         string   `json:"model"`
	Year          *int32   `json:"year"`
	Serial        string   `json:"serial"`
	Notes         string   `json:"notes"`
	Status        *string  `json:"status,omitempty"`
	Quantity      *qty.Qty `json:"quantity,omitempty"`
	Unit          string   `json:"unit,omitempty"`
	PartNumber    string   `json:"part_number,omitempty"`
	Spec          string   `json:"spec,omitempty"`
	Equivalents   string   `json:"equivalents,omitempty"`
	Location      string   `json:"location,omitempty"`
	MinStock      *qty.Qty `json:"min_stock,omitempty"`
	Origin        string   `json:"origin,omitempty"`
	CoverThumbURL *string  `json:"cover_thumb_url"`
	// Vehicles (repairs, projects): what kind, and (detail) what the odometer
	// showed last.
	VehicleType  string           `json:"vehicle_type,omitempty"`
	Generation   string           `json:"generation,omitempty"`
	EngineCode   string           `json:"engine_code,omitempty"`
	DistanceUnit string           `json:"distance_unit,omitempty"`
	Odometer     *odometerReading `json:"odometer,omitempty"`
	// Only the workshop's people see it (handy to know for those who do).
	PeopleOnly bool `json:"people_only,omitempty"`
	// Repairs: how it ended (absent: not recorded), why it was not fixed, and
	// the repair in three lines (see outcome.go).
	Outcome       string `json:"outcome,omitempty"`
	OutcomeReason string `json:"outcome_reason,omitempty"`
	Symptom       string `json:"symptom,omitempty"`
	Cause         string `json:"cause,omitempty"`
	Fix           string `json:"fix,omitempty"`
	// Tools: how many physical units, and how many need attention
	// (needs calibration, partly working, broken or in repair).
	UnitCount             *int32 `json:"unit_count,omitempty"`
	UnitsNeedingAttention *int32 `json:"units_needing_attention,omitempty"`
	// Tools (lists): units past their calibration date, and the first date to
	// come when it is within 30 days.
	UnitsOverdue   int32     `json:"units_overdue,omitempty"`
	CalibrationDue string    `json:"calibration_due,omitempty"`
	PhotoCount     int32     `json:"photo_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// Detail only.
	Workshop *assetWorkshop          `json:"workshop,omitempty"`
	Photos   []assetPhotoResponse    `json:"photos,omitempty"`
	Stock    []stockMovementResponse `json:"stock,omitempty"`
	Units    []unitResponse          `json:"units,omitempty"`
	// Tools: the calibrations of its units, the latest first.
	Calibrations []calibration      `json:"calibrations,omitempty"`
	Log          []logEntryResponse `json:"log,omitempty"` // devices and tools
	// The lists come a page at a time (see asset_pages.go): the first page
	// is here, with the totals and whether older ones remain.
	LogTotal         *int32              `json:"log_total,omitempty"`
	LogHasMore       bool                `json:"log_has_more,omitempty"`
	LogPhotos        []logPhotoWithEntry `json:"log_photos,omitempty"`
	LogPhotoTotal    *int32              `json:"log_photo_total,omitempty"`
	LogPhotosHasMore bool                `json:"log_photos_has_more,omitempty"`
	StockTotal       *int32              `json:"stock_total,omitempty"`
	StockHasMore     bool                `json:"stock_has_more,omitempty"`
	PartsUsedUses    *int32              `json:"parts_used_uses,omitempty"`
	PartsUsedParts   *int32              `json:"parts_used_parts,omitempty"` // how many different ones
	PartsUsedHasMore bool                `json:"parts_used_has_more,omitempty"`
	// Tools: the jobs it was used on (first page, total).
	UsedIn        []toolUse `json:"used_in,omitempty"`
	UsedInTotal   *int32    `json:"used_in_total,omitempty"`
	UsedInHasMore bool      `json:"used_in_has_more,omitempty"`
	// Projects, members only: the bill of materials.
	BOM *[]bomLine `json:"bom,omitempty"`
	// Members only: what the parts used on it cost, and (repairs, projects)
	// what buying those still missing should come to.
	PartsCost   *costSum `json:"parts_cost,omitempty"`
	BOMEstimate *costSum `json:"bom_estimate,omitempty"`
	// Parts (members only, like them): the last and average price, once one is recorded.
	Price *partPrice `json:"price,omitempty"`
	// What was taken out and fitted, from its logbook: members, and visitors
	// where the workshop shows its parts.
	Fitted []fittedPart `json:"fitted,omitempty"`
	// Devices, members only: the parts used on it.
	PartsUsed []partUsedResponse `json:"parts_used,omitempty"`
	// The workshop's people only: manuals, schematics, datasheets.
	Documents *[]documentResponse `json:"documents,omitempty"` // present (maybe empty) for them
	// Visitors: the links among them that may be shown to anyone.
	Links []documentResponse `json:"links,omitempty"`
	// Devices, and only for the workshop's own people: whose it is.
	Owner *deviceOwner `json:"owner,omitempty"`
	// Vehicles, also only for them: plate, VIN and the like.
	Identity *vehicleIdentity `json:"identity,omitempty"`
	// Vehicles (detail): how original its parts are (there, though empty), and for
	// the workshop's people how many bags of parts there are and what is out.
	Originality []originalPart `json:"originality,omitzero"`
	Bags        *bagCounts     `json:"bags,omitempty"`
	// The vehicle it is a part of (also in lists), and a vehicle's parts with a
	// page of their own (there, though empty): vehicle_pieces.go.
	PartOf *pieceOf `json:"part_of,omitempty"`
	Pieces []piece  `json:"pieces,omitzero"`
	// Vehicles in a list, the workshop's people only: how many times parts of it
	// are out for work, and how many of those should have been back.
	SentOpen    int32 `json:"sent_open,omitempty"`
	SentOverdue int32 `json:"sent_overdue,omitempty"`
	// Repairs, the workshop's people only: what was billed for it.
	Invoices  *[]invoiceSummary  `json:"invoices,omitempty"`
	Estimates *[]estimateSummary `json:"estimates,omitempty"`
	CanEdit   bool               `json:"can_edit"`
	CanDelete bool               `json:"can_delete"`
	// Repairs and projects: comments in its discussion (visible ones).
	Discussion *int32 `json:"discussion,omitempty"`
	// Repairs and projects asking for help: how many problems (lists), and
	// what each is stuck on (detail; each a thread in the discussion).
	HelpCount int32        `json:"help_count,omitempty"`
	HelpOpen  []helpWanted `json:"help_open,omitempty"`
	// Devices and tools with a brand and model (detail): its model page.
	ModelPage *modelRef `json:"model_page,omitempty"`
	// Who can be followed: how many do, and whether the viewer does.
	Follow *followState `json:"follow,omitempty"`
	// Detail, the workshop's people only: it is offered to someone (handovers.go).
	Handover *pendingOffer `json:"handover,omitempty"`
	// Items with a logbook: working notes still open (detail), or whether
	// there are any (lists).
	Drafts    []logDraft `json:"drafts,omitempty"`
	NotesOpen bool       `json:"notes_open,omitempty"`
	// Its tags (detail): chosen on it (manual) and from #tags in its notes.
	Tags []tagRef `json:"tags,omitempty"`
	// Repairs (detail): the workshop's service it is done under.
	Service *assetService `json:"service,omitempty"`
	// Repairs and projects: "3 of 7 jobs done" (jobs.go), and (detail) the
	// jobs, how long the entries took in all where the viewer may see it, and
	// what it cost (members only, costs.go).
	JobsDone  *int32     `json:"jobs_done,omitempty"`
	JobsTotal *int32     `json:"jobs_total,omitempty"`
	Jobs      []itemJob  `json:"jobs,omitzero"` // there, though empty: it can have jobs
	Minutes   *int64     `json:"minutes,omitempty"`
	Costs     *itemCosts `json:"costs,omitempty"`
	// Items with a logbook (detail): sheets of readings, checklists, and the
	// checklists not finished yet.
	ReadingsTotal   int32 `json:"readings_total,omitempty"`
	ChecklistsTotal int32 `json:"checklists_total,omitempty"`
	ChecklistsOpen  int32 `json:"checklists_open,omitempty"`
	// Search engines may list its page (detail; the view findable_items).
	Findable bool `json:"findable,omitempty"`
}

type assetService struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// withService adds the service a repair is done under (if it has one).
func (s *Server) withService(ctx context.Context, resp *assetResponse, a store.Asset) error {
	if !a.ServiceID.Valid {
		return nil
	}
	svc, err := s.q.GetWorkshopService(ctx, a.ServiceID.Int64)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	resp.Service = &assetService{ID: svc.ID, Name: svc.Name, Category: svc.Category}
	return nil
}

// checkAssetService: a repair's service must be one of its workshop's own, for
// its field (0 or nil: none). Returns the value to store and a message for a
// bad one.
func (s *Server) checkAssetService(ctx context.Context, kind, field string, workshopID int64, id *int64) (pgtype.Int8, string, error) {
	if id == nil || *id == 0 {
		return pgtype.Int8{}, "", nil
	}
	if kind != "device" {
		return pgtype.Int8{}, "Only repairs can be done under a service.", nil
	}
	svc, err := s.q.GetWorkshopService(ctx, *id)
	if isNotFound(err) || (err == nil && svc.WorkshopID != workshopID) {
		return pgtype.Int8{}, "Choose one of this workshop's services.", nil
	}
	if err != nil {
		return pgtype.Int8{}, "", err
	}
	if svc.Field != field && svc.Field != fieldBoth {
		return pgtype.Int8{}, "That service is for " + map[string]string{fieldElectronics: "electronics", fieldVehicle: "vehicles"}[svc.Field] + ". Choose another one.", nil
	}
	return pgtype.Int8{Int64: svc.ID, Valid: true}, "", nil
}

type assetWorkshop struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
}

func (s *Server) toAssetResponse(a store.Asset) assetResponse {
	r := assetResponse{
		ID: a.ID, Kind: a.Kind, Field: a.Field, Name: a.Name, Brand: a.Brand, Model: a.Model, Serial: a.Serial,
		Notes: a.Notes, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, PeopleOnly: a.PeopleOnly,
		Outcome: a.Outcome.String, OutcomeReason: a.OutcomeReason, Symptom: a.Symptom, Cause: a.Cause, Fix: a.Fix,
		VehicleType: a.VehicleType.String, Generation: a.Generation, EngineCode: a.EngineCode, DistanceUnit: a.DistanceUnit.String,
	}
	if a.Year.Valid {
		r.Year = &a.Year.Int32
	}
	if a.Status.Valid {
		r.Status = &a.Status.String
	}
	if a.Kind == "part" {
		r.Quantity, r.MinStock, r.Unit, r.PartNumber, r.Spec = a.Quantity, a.MinStock, a.Unit, a.PartNumber, a.Spec
		r.Equivalents, r.Location, r.Origin = a.Equivalents, a.Location, a.Origin.String
	}
	return r
}

// ---- access ------------------------------------------------------------------------

type assetCtx struct {
	a         store.Asset
	w         *store.Workshop // nil when its workshop was deleted
	role      workshop.Role
	user      authn.Principal
	canEdit   bool
	canDelete bool
	// canSeeOwner: the device owner's personal details go to the workshop's
	// people (any role) and, once the workshop is gone, to whoever added it.
	canSeeOwner bool
	// post: comments on a post (posts.go) use this context too; a is then
	// only its content id, kind "post" and author.
	post *store.Post
}

// withOwner adds the device owner's details to r when the caller may see them.
func (ac assetCtx) withOwner(r *assetResponse, a store.Asset) {
	if ac.canSeeOwner && a.Kind == "device" {
		r.Owner = &deviceOwner{Name: a.OwnerName, Address: a.OwnerAddress, Contact: a.OwnerContact}
	}
}

// loadAsset resolves :id and what the caller may do with it. Assets the
// caller may not see answer 404, so their existence is not revealed.
func (s *Server) loadAsset(c *gin.Context) (assetCtx, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return assetCtx{}, false
	}
	return s.loadAssetID(c, id)
}

// loadAssetID is loadAsset for an asset known by its id (e.g. a comment's).
func (s *Server) loadAssetID(c *gin.Context, id int64) (assetCtx, bool) {
	ctx := c.Request.Context()
	a, err := s.q.GetAsset(ctx, id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return assetCtx{}, false
	}
	if err != nil {
		internalError(c, err)
		return assetCtx{}, false
	}
	p, signedIn := authn.FromContext(c)
	ac := assetCtx{a: a, user: p}
	mine := signedIn && a.CreatedBy.Valid && a.CreatedBy.Int64 == p.UserID

	if !a.WorkshopID.Valid { // its workshop was deleted: the maker keeps it
		if !mine {
			apiError(c, http.StatusNotFound, "not_found", "Not found.")
			return assetCtx{}, false
		}
		ac.canEdit, ac.canDelete, ac.canSeeOwner = true, true, true
		return ac, true
	}
	w, err := s.q.GetWorkshopByID(ctx, a.WorkshopID.Int64)
	if err != nil {
		internalError(c, err)
		return assetCtx{}, false
	}
	if signedIn {
		r, err := s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return assetCtx{}, false
		}
		ac.role = workshop.Role(r)
	}
	if !workshop.CanView(workshop.Visibility(w.Visibility), ac.role, signedIn) ||
		((a.Kind == "part" || a.PeopleOnly) && !ac.role.Valid()) {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return assetCtx{}, false
	}
	ac.w = &w
	ac.canSeeOwner = ac.role.Valid()
	ac.canEdit = ac.role.Can(workshop.EditContent)
	ac.canDelete = ac.role.Can(workshop.EditSettings) || (ac.canEdit && mine)
	return ac, true
}

func requireAssetEdit(c *gin.Context, ac assetCtx) bool {
	if ac.canEdit {
		return true
	}
	apiError(c, http.StatusForbidden, "forbidden", "You do not have permission to do that.")
	return false
}

// ---- a workshop's items --------------------------------------------------------------

type assetListQuery struct {
	Kind      string `form:"kind"`
	Page      int32  `form:"page" binding:"omitempty,min=1,max=10000"`
	Q         string `form:"q"`         // search words
	Status    string `form:"status"`    // devices: one repair status
	Outcome   string `form:"outcome"`   // repairs that ended so; "unrecorded": done, and nobody said how
	Service   int64  `form:"service"`   // devices done under this service
	Attention bool   `form:"attention"` // tools: only those with a unit needing attention
	Due       bool   `form:"due"`       // tools: only those to calibrate within 30 days, or sooner
	SentOut   bool   `form:"sent_out"`  // vehicles: only those with parts out for work
	Low       bool   `form:"low"`       // parts: only those that ran out or fell below their minimum
	Open      bool   `form:"open"`      // devices not done yet (on the bench)
}

// searchWords splits a search into at most 8 words, each escaped for LIKE.
func searchWords(q string) []string {
	words := strings.Fields(q)
	if len(words) > 8 {
		words = words[:8]
	}
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	out := make([]string, 0, len(words))
	for _, w := range words {
		if r := []rune(w); len(r) > 40 {
			w = string(r[:40])
		}
		out = append(out, esc.Replace(w))
	}
	return out
}

// GET /v1/workshops/:slug/assets?kind=device&page=2
func (s *Server) listWorkshopAssets(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	var in assetListQuery
	if err := c.ShouldBindQuery(&in); err != nil || (in.Kind != "" && !assetKinds[in.Kind]) ||
		(in.Outcome != "" && in.Outcome != "unrecorded" && !outcomes[in.Outcome]) ||
		(in.Status != "" && !deviceStatuses[in.Status] && !projectStatuses[in.Status]) || len([]rune(in.Q)) > 200 || strings.ContainsRune(in.Q, 0) {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown kind or page.")
		return
	}
	if in.Page == 0 {
		in.Page = 1
	}
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	members := wc.role.Valid() // only members see parts
	if in.Kind == "part" && !members {
		apiError(c, http.StatusForbidden, "members_only", "Only members can see this workshop's parts.")
		return
	}
	ctx := c.Request.Context()
	words := searchWords(in.Q)
	counts, err := s.q.CountWorkshopAssets(ctx, store.CountWorkshopAssetsParams{WorkshopID: pgtype.Int8{Int64: wc.w.ID, Valid: true}, Members: members, Words: words, Field: field})
	if err != nil {
		internalError(c, err)
		return
	}
	rows, err := s.q.ListWorkshopAssets(ctx, store.ListWorkshopAssetsParams{
		WorkshopID: pgtype.Int8{Int64: wc.w.ID, Valid: true}, Kind: in.Kind, Field: field, Members: members,
		Words: words, Status: in.Status, Outcome: in.Outcome, Attention: in.Attention, Due: in.Due, SentOut: in.SentOut && members, Low: in.Low, OpenOnly: in.Open,
		ServiceID: in.Service,
		MaxRows:   assetsPerPage, SkipRows: (in.Page - 1) * assetsPerPage,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	byKind := map[string]int32{"device": 0, "tool": 0}
	if members {
		byKind["part"] = 0
	}
	var total int32
	for _, k := range counts {
		byKind[k.Kind] = k.N
		if in.Kind == "" || in.Kind == k.Kind {
			total += k.N
		}
	}
	if in.Status != "" || in.Outcome != "" || in.Attention || in.Due || in.SentOut || in.Low || in.Open || in.Service != 0 { // narrower than a kind: the list counts itself
		total = 0
		if len(rows) > 0 {
			total = rows[0].TotalRows
		}
	}
	out := make([]assetResponse, 0, len(rows))
	for _, r := range rows {
		resp := s.toAssetResponse(store.Asset{
			ID: r.ID, WorkshopID: r.WorkshopID, Kind: r.Kind, Field: r.Field, Name: r.Name, Brand: r.Brand, Model: r.Model,
			VehicleType: r.VehicleType, Generation: r.Generation, EngineCode: r.EngineCode, DistanceUnit: r.DistanceUnit,
			Year: r.Year, Serial: r.Serial, Notes: r.Notes, Status: r.Status, Quantity: r.Quantity,
			CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, Outcome: r.Outcome, PeopleOnly: r.PeopleOnly,
			Unit: r.Unit, PartNumber: r.PartNumber, Spec: r.Spec, Equivalents: r.Equivalents, Location: r.Location, MinStock: r.MinStock, Origin: r.Origin,
		})
		resp.PhotoCount = r.PhotoCount
		if hasStatus(r.Kind) {
			resp.HelpCount = r.OpenHelp
			resp.JobsDone, resp.JobsTotal = &r.JobsDone, &r.Jobs
		}
		resp.NotesOpen, resp.SentOpen, resp.SentOverdue = r.NotesOpen, r.SentOpen, r.SentOverdue
		if r.Kind == "tool" {
			n, bad := r.UnitCount, r.UnitsNeedingAttention
			resp.UnitCount, resp.UnitsNeedingAttention = &n, &bad
			resp.UnitsOverdue = r.UnitsOverdue
			if calibrationState(r.CalibrationDue, "", time.Now()) == "soon" {
				resp.CalibrationDue = dayText(r.CalibrationDue)
			}
		}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			resp.CoverThumbURL = &u
		}
		out = append(out, resp)
	}
	if err := s.listWithVehicles(ctx, wc.user.UserID, out); err != nil {
		internalError(c, err)
		return
	}
	var overdue int32 // tools past their calibration date, for those who keep them
	if in.Kind == "tool" && members {
		if overdue, err = s.q.CountOverdueTools(ctx, store.CountOverdueToolsParams{WorkshopID: pgInt8(wc.w.ID), Field: field}); err != nil {
			internalError(c, err)
			return
		}
	}
	var late int32 // vehicles with parts that should have been back
	if hasStatus(in.Kind) && members && field != fieldElectronics {
		if late, err = s.q.CountSentOutOverdue(ctx, store.CountSentOutOverdueParams{WorkshopID: pgInt8(wc.w.ID), Kind: in.Kind}); err != nil {
			internalError(c, err)
			return
		}
	}
	s.peopleJSON(c, http.StatusOK, gin.H{
		"assets": out, "counts": byKind, "page": in.Page, "per_page": assetsPerPage, "total": total,
		"can_add": wc.role.Can(workshop.EditContent), "calibrations_overdue": overdue, "sent_out_overdue": late,
	})
}

// POST /v1/workshops/:slug/assets
func (s *Server) createAsset(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditContent) {
		return
	}
	var in assetInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(in.Kind, false); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	field, msg := fieldOf(in.Field, in.Kind, wc.w.Fields)
	if msg == "" && field == fieldVehicle && in.Status != nil && *in.Status == "breadboard" {
		msg = "Breadboard is a status for electronics only."
	}
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "field", "message": msg})
		return
	}
	if wrong, msg := in.cleanVehicle(field, in.Kind); msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": wrong, "message": msg})
		return
	}
	odo, ok := odometerOf(c, store.Asset{Field: field, Kind: in.Kind, DistanceUnit: text(in.DistanceUnit)}, in.Odometer)
	if !ok {
		return
	}
	firstEntry, msg := cleanLogBody(in.FirstEntry)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	started, msg := workedAt(in.StartedOn, in.TZ, time.Now())
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "started_on", "message": msg})
		return
	}
	manual, msg := in.manualTags()
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	serviceID, msg, err := s.checkAssetService(ctx, in.Kind, field, wc.w.ID, in.ServiceID)
	if err != nil {
		internalError(c, err)
		return
	}
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "service_id", "message": msg})
		return
	}
	var a store.Asset
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		var err error
		a, err = q.CreateAsset(ctx, store.CreateAssetParams{
			ServiceID:  serviceID,
			PeopleOnly: in.PeopleOnly && in.Kind != "part",
			WorkshopID: pgtype.Int8{Int64: wc.w.ID, Valid: true}, Kind: in.Kind, Field: field, Name: in.Name,
			Brand: in.Brand, Model: in.Model, Year: optInt4(in.Year), Serial: assetSerial(in), Notes: in.Notes,
			Status: optText(in.Status), Quantity: in.Quantity,
			Unit: in.Unit, PartNumber: in.PartNumber, Spec: in.Spec, Equivalents: in.Equivalents, Location: in.Location, MinStock: in.MinStock,
			Origin:    pgtype.Text{String: in.Origin, Valid: in.Origin != ""},
			OwnerName: in.Owner.Name, OwnerAddress: in.Owner.Address, OwnerContact: in.Owner.Contact,
			CreatedBy:   pgtype.Int8{Int64: wc.user.UserID, Valid: true},
			VehicleType: text(in.VehicleType), Generation: in.Generation, EngineCode: in.EngineCode, DistanceUnit: text(in.DistanceUnit),
		})
		if err != nil {
			return err
		}
		if !in.Identity.empty() {
			if err := saveIdentity(ctx, q, a.ID, in.Identity); err != nil {
				return err
			}
		}
		if err := saveVehicleOf(ctx, c, q, a, in.VehicleID, wc.user.UserID); err != nil {
			return err
		}
		// Its tags: from its notes, and chosen on it.
		if err := syncTags(ctx, q, a.ContentID, "text", extractTags(in.Notes)); err != nil {
			return err
		}
		if err := syncTags(ctx, q, a.ContentID, "manual", manual); err != nil {
			return err
		}
		// Repairs and projects start their logbook: received (or idea), when,
		// by whom, and what was found if it was written.
		if hasStatus(in.Kind) && a.Status.Valid {
			first, err := q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{
				AssetID: a.ID, Body: firstEntry, Status: a.Status, CreatedBy: pgtype.Int8{Int64: wc.user.UserID, Valid: true},
				WorkedAt: pgtype.Timestamptz{Time: started, Valid: true}, Odometer: odo.value, OdometerUnit: odo.unit,
			})
			if err != nil {
				return err
			}
			if err := syncTags(ctx, q, first.ContentID, "text", extractTags(firstEntry)); err != nil {
				return err
			}
		}
		if in.Kind == "tool" && len(in.UnitList) > 0 { // each unit as described
			for i, u := range in.UnitList {
				if u.Label == "" && len(in.UnitList) > 1 {
					u.Label = fmt.Sprintf("Unit %d", i+1)
				}
				if _, err := q.AddAssetUnit(ctx, store.AddAssetUnitParams{
					AssetID: a.ID, Label: u.Label, Serial: u.Serial, Condition: u.Condition, ConditionNote: u.ConditionNote,
				}); err != nil {
					return err
				}
			}
			return nil
		}
		if in.Kind == "tool" { // n identical units; the serial belongs to the first
			for i := int32(1); i <= *in.Units; i++ {
				label, serial := "", ""
				if *in.Units > 1 {
					label = fmt.Sprintf("Unit %d", i)
				}
				if i == 1 {
					serial = in.Serial
				}
				if _, err := q.AddAssetUnit(ctx, store.AddAssetUnitParams{
					AssetID: a.ID, Label: label, Serial: serial, Condition: in.Condition,
				}); err != nil {
					return err
				}
			}
			return nil
		}
		if in.Kind != "part" || *in.Quantity == 0 {
			return nil
		}
		// The opening stock is the first movement of the part's history.
		first := store.AddStockMovementParams{
			AssetID: a.ID, Delta: *in.Quantity, Reason: "Starting stock",
			CreatedBy: pgtype.Int8{Int64: wc.user.UserID, Valid: true},
		}
		if in.Price != nil {
			first.Shop = in.Price.Shop
			if first.Cost, first.Currency, err = priceValues(ctx, c, q, wc.w.ID, wc.w.Currency, *in.Price); err != nil {
				return err
			}
		}
		_, err = q.AddStockMovement(ctx, first)
		return err
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	resp := s.toAssetResponse(a)
	if err := s.withService(ctx, &resp, a); err != nil {
		internalError(c, err)
		return
	}
	resp.CanEdit, resp.CanDelete = true, true
	maker := assetCtx{canSeeOwner: true} // one of the workshop's people
	maker.withOwner(&resp, a)
	if err := s.withIdentity(ctx, maker, &resp, a); err != nil {
		internalError(c, err)
		return
	}
	if in.Kind == "tool" {
		n, attention := *in.Units, int32(0)
		for _, u := range in.UnitList {
			if needsAttention(u.Condition) {
				attention++
			}
		}
		if len(in.UnitList) == 0 && needsAttention(in.Condition) {
			attention = n
		}
		resp.UnitCount, resp.UnitsNeedingAttention = &n, &attention
	}
	s.peopleJSON(c, http.StatusCreated, resp)
}

// ---- one asset --------------------------------------------------------------------------

// GET /v1/assets/:id
func (s *Server) getAsset(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	resp := s.toAssetResponse(ac.a)
	resp.CanEdit, resp.CanDelete = ac.canEdit, ac.canDelete
	ac.withOwner(&resp, ac.a)
	if err := s.withIdentity(c.Request.Context(), ac, &resp, ac.a); err != nil {
		internalError(c, err)
		return
	}
	if err := s.withOdometer(c, &resp, ac.a); err != nil {
		internalError(c, err)
		return
	}
	if err := s.withOriginality(ctx, ac, &resp); err != nil {
		internalError(c, err)
		return
	}
	if err := s.withBags(ctx, ac, &resp); err != nil {
		internalError(c, err)
		return
	}
	if err := s.withPieces(ctx, ac, &resp); err != nil {
		internalError(c, err)
		return
	}
	if err := s.withService(ctx, &resp, ac.a); err != nil {
		internalError(c, err)
		return
	}
	if hasBOM(ac.a.Kind) {
		n, err := s.q.DiscussionCount(ctx, ac.a.ContentID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Discussion = &n
	}
	if hasStatus(ac.a.Kind) {
		if err := s.withHelp(ctx, &resp, ac); err != nil {
			internalError(c, err)
			return
		}
	}
	if hasJobs(ac.a.Kind) {
		if err := s.withJobs(ctx, &resp, ac); err != nil {
			internalError(c, err)
			return
		}
	}
	if err := s.withModel(ctx, &resp, ac); err != nil {
		internalError(c, err)
		return
	}
	if canFollowItem(ac) {
		f, err := s.followed(ctx, ac.user.UserID, followOf{item: ac.a.ID})
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Follow = f
	}
	if hasLogbook(ac.a.Kind) && ac.role.Valid() {
		offer, err := s.pendingOffer(ctx, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		if offer != nil && !ac.canDelete && offer.byEmail {
			offer.To = "someone by email"
		}
		resp.Handover = offer
	}
	if tags, err := s.q.ListContentTags(ctx, ac.a.ContentID); err != nil {
		internalError(c, err)
		return
	} else {
		for _, t := range tags {
			resp.Tags = append(resp.Tags, tagRef{Name: t.Name, Label: t.Label, Manual: t.Manual})
		}
	}
	if hasLogbook(ac.a.Kind) {
		if err := s.withDrafts(ctx, &resp, ac); err != nil {
			internalError(c, err)
			return
		}
		n, err := s.q.ItemSheetCounts(ctx, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.ReadingsTotal, resp.ChecklistsTotal, resp.ChecklistsOpen = n.Readings, n.Checklists, n.OpenChecklists
	}
	if hasBOM(ac.a.Kind) && ac.role.Valid() { // the BOM lists parts: members only
		lines, err := s.bom(c, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.BOM, resp.BOMEstimate = &lines, bomEstimate(lines)
	}
	if hasLogbook(ac.a.Kind) && ac.role.Valid() { // parts are members only, so is what went in
		used, more, err := s.partsUsedPage(c, ac, 0, partsUsedPageSize)
		if err != nil {
			internalError(c, err)
			return
		}
		totals, err := s.q.PartsUsedTotals(ctx, pgtype.Int8{Int64: ac.a.ID, Valid: true})
		if err != nil {
			internalError(c, err)
			return
		}
		resp.PartsUsed, resp.PartsUsedHasMore = used, more
		resp.PartsUsedUses, resp.PartsUsedParts = &totals.Uses, &totals.Parts
		if resp.PartsCost, err = s.partsCost(ctx, ac.a.ID); err != nil {
			internalError(c, err)
			return
		}
	}
	if hasLogbook(ac.a.Kind) && (ac.role.Valid() || (ac.w != nil && ac.w.ShowParts)) {
		fitted, err := s.fittedParts(ctx, ac.a.ID, ac.role.Valid())
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Fitted = fitted
	}
	if ac.a.Kind == "device" && ac.w != nil && ac.role.Valid() {
		invoices, err := s.repairInvoices(ctx, ac.w.ID, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		estimates, err := s.repairEstimates(ctx, ac.w.ID, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Invoices, resp.Estimates = &invoices, &estimates
	}
	docs, err := s.assetDocuments(c, ac)
	if err != nil {
		internalError(c, err)
		return
	}
	if ac.canSeeDocuments() {
		resp.Documents = &docs
	} else {
		resp.Links = publicLinks(docs)
	}
	if hasLogbook(ac.a.Kind) {
		log, more, err := s.logPage(c, ac, 0, 0, 0, logPageSize)
		if err != nil {
			internalError(c, err)
			return
		}
		total, err := s.q.CountAssetLog(ctx, store.CountAssetLogParams{AssetID: ac.a.ID})
		if err != nil {
			internalError(c, err)
			return
		}
		photos, photosMore, err := s.logPhotosPage(c, ac, 0, logPhotoPageSize)
		if err != nil {
			internalError(c, err)
			return
		}
		photoTotal, err := s.q.CountAssetLogPhotos(ctx, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Log, resp.LogHasMore, resp.LogTotal = log, more, &total
		resp.LogPhotos, resp.LogPhotosHasMore, resp.LogPhotoTotal = photos, photosMore, &photoTotal
	}
	if ac.w != nil {
		resp.Workshop = &assetWorkshop{Slug: ac.w.Slug, Name: ac.w.Name, Visibility: ac.w.Visibility}
		if resp.Findable, err = s.q.ItemIsFindable(ctx, ac.a.ID); err != nil {
			internalError(c, err)
			return
		}
	}
	photos, err := s.q.ListAssetPhotos(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	resp.Photos = make([]assetPhotoResponse, 0, len(photos))
	for _, p := range photos {
		resp.Photos = append(resp.Photos, assetPhotoResponse{
			ID: p.ID, URL: s.store.URL(p.Key), ThumbURL: s.store.URL(p.ThumbKey), Width: p.Width, Height: p.Height,
			Caption: p.Caption,
		})
	}
	resp.PhotoCount = int32(len(photos))
	if len(photos) > 0 {
		u := resp.Photos[0].ThumbURL
		resp.CoverThumbURL = &u
	}
	if ac.a.Kind == "tool" {
		units, err := s.q.ListAssetUnits(ctx, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Units = make([]unitResponse, 0, len(units))
		var bad int32
		for _, u := range units {
			resp.Units = append(resp.Units, toUnitResponse(u))
			if needsAttention(u.Condition) {
				bad++
			}
		}
		n := int32(len(units))
		resp.UnitCount, resp.UnitsNeedingAttention = &n, &bad
		if resp.Calibrations, err = s.calibrations(ctx, ac.a.ID); err != nil {
			internalError(c, err)
			return
		}
		uses, more, err := s.toolUsesPage(c, ac, 0, toolUsesPageSize)
		if err != nil {
			internalError(c, err)
			return
		}
		total, err := s.q.CountToolUses(ctx, store.CountToolUsesParams{ToolID: ac.a.ID, Members: ac.role.Valid()})
		if err != nil {
			internalError(c, err)
			return
		}
		resp.UsedIn, resp.UsedInHasMore, resp.UsedInTotal = uses, more, &total
	}
	if ac.a.Kind == "part" {
		moves, more, err := s.stockPage(c, ac, 0, stockPageSize)
		if err != nil {
			internalError(c, err)
			return
		}
		total, err := s.q.CountStockMovements(ctx, ac.a.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.Stock, resp.StockHasMore, resp.StockTotal = moves, more, &total
		if resp.Price, err = s.partPrice(ctx, ac.a.ID); err != nil {
			internalError(c, err)
			return
		}
	}
	s.peopleJSON(c, http.StatusOK, resp)
}

// PATCH /v1/assets/:id (the kind cannot change; stock moves via /stock)
func (s *Server) updateAsset(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	a := ac.a
	identity, err := identityOf(c.Request.Context(), s.q, a)
	if err != nil {
		internalError(c, err)
		return
	}
	in := assetInput{Field: a.Field, vehicleInput: vehicleOf(a), Identity: identity, PeopleOnly: a.PeopleOnly, Name: a.Name, Brand: a.Brand, Model: a.Model, Serial: a.Serial, Notes: a.Notes,
		Unit: a.Unit, PartNumber: a.PartNumber, Spec: a.Spec, Equivalents: a.Equivalents, Location: a.Location, Origin: a.Origin.String,
		Owner: deviceOwner{Name: a.OwnerName, Address: a.OwnerAddress, Contact: a.OwnerContact}}
	if a.MinStock != nil {
		least := *a.MinStock // a copy, as below
		in.MinStock = &least
	}
	if a.Year.Valid {
		y := a.Year.Int32
		in.Year = &y
	}
	if a.Status.Valid {
		st := a.Status.String // a copy: decoding must not overwrite the old status
		in.Status = &st
	}
	if a.ServiceID.Valid {
		sid := a.ServiceID.Int64
		in.ServiceID = &sid
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	in.Quantity = nil // not editable here
	if a.Kind == "part" {
		in.Quantity = a.Quantity
	}
	if msg := in.clean(a.Kind, true); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	in.Kind = a.Kind
	if in.Field != a.Field { // marked differently: only as its workshop works
		fields, err := s.workshopFieldsOf(c.Request.Context(), a.WorkshopID)
		if err != nil {
			internalError(c, err)
			return
		}
		var msg string
		if in.Field, msg = fieldOf(in.Field, a.Kind, fields); msg != "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "field", "message": msg})
			return
		}
	}
	if in.Serial == "" && in.Field != a.Field {
		in.Serial = a.Serial // a form for vehicles asks for no serial number: it becomes the VIN
	}
	if wrong, msg := in.cleanVehicle(in.Field, a.Kind); msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": wrong, "message": msg})
		return
	}
	manual, msg := in.manualTags()
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	serviceID, msg, err := s.checkAssetService(c.Request.Context(), a.Kind, in.Field, a.WorkshopID.Int64, in.ServiceID)
	if err != nil {
		internalError(c, err)
		return
	}
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "service_id", "message": msg})
		return
	}
	var updated store.Asset
	save := store.UpdateAssetParams{
		ServiceID: serviceID, Field: in.Field, PeopleOnly: in.PeopleOnly && a.Kind != "part",
		ID: a.ID, Name: in.Name, Brand: in.Brand, Model: in.Model, Year: optInt4(in.Year),
		Serial: assetSerial(in), Notes: in.Notes, Status: optText(in.Status),
		Unit: in.Unit, PartNumber: in.PartNumber, Spec: in.Spec, Equivalents: in.Equivalents, Location: in.Location, MinStock: in.MinStock,
		Origin:    pgtype.Text{String: in.Origin, Valid: in.Origin != ""},
		OwnerName: in.Owner.Name, OwnerAddress: in.Owner.Address, OwnerContact: in.Owner.Contact,
		VehicleType: text(in.VehicleType), Generation: in.Generation, EngineCode: in.EngineCode, DistanceUnit: text(in.DistanceUnit),
	}
	err = s.inTx(c.Request.Context(), func(tx pgx.Tx, q *store.Queries) error {
		if updated, err = q.UpdateAsset(c.Request.Context(), save); err != nil {
			return err
		}
		if err := saveVehicleOf(c.Request.Context(), c, q, updated, in.VehicleID, ac.user.UserID); err != nil || in.Identity == identity {
			return err
		}
		return saveIdentity(c.Request.Context(), q, a.ID, in.Identity)
	})
	if !answered(c, err) {
		return
	}
	if err := syncTags(c.Request.Context(), s.q, a.ContentID, "text", extractTags(in.Notes)); err != nil {
		internalError(c, err)
		return
	}
	if in.Tags != nil {
		if err := syncTags(c.Request.Context(), s.q, a.ContentID, "manual", manual); err != nil {
			internalError(c, err)
			return
		}
	}
	if hasStatus(a.Kind) && updated.Status.Valid && (!a.Status.Valid || a.Status.String != updated.Status.String) {
		// The logbook records every status change, also those made here.
		if _, err := s.q.AddAssetLogEntry(c.Request.Context(), store.AddAssetLogEntryParams{
			AssetID: a.ID, Status: updated.Status, CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
		}); err != nil {
			internalError(c, err)
			return
		}
	}
	resp := s.toAssetResponse(updated)
	resp.CanEdit, resp.CanDelete = ac.canEdit, ac.canDelete
	ac.withOwner(&resp, updated)
	if err := s.withIdentity(c.Request.Context(), ac, &resp, updated); err != nil {
		internalError(c, err)
		return
	}
	if err := s.withService(c.Request.Context(), &resp, updated); err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, resp)
}

// DELETE /v1/assets/:id
func (s *Server) deleteAsset(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	if !ac.canDelete {
		apiError(c, http.StatusForbidden, "forbidden", "You do not have permission to do that.")
		return
	}
	ctx := c.Request.Context()
	keys, err := s.q.ListAllAssetPhotoKeys(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	docKeys, err := s.q.ListAllAssetDocumentKeys(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	logKeys, err := s.q.ListLogPhotoKeysOfAsset(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	logAttKeys, err := s.q.ListLogAttachmentKeysOfAsset(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	commentKeys, err := s.q.ListCommentPhotoKeysOfAsset(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	bagKeys, err := s.q.ListBagPhotoKeys(ctx, store.ListBagPhotoKeysParams{AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if err := withdrawHandovers(ctx, q, ac); err != nil {
			return err
		}
		return q.DeleteAsset(ctx, ac.a.ID)
	})
	if err != nil {
		internalError(c, err)
		return
	}
	for _, k := range keys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
	}
	for _, k := range docKeys {
		s.deleteQuietly(k)
	}
	for _, k := range logKeys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
	}
	for _, k := range logAttKeys {
		s.deleteQuietly(k)
	}
	for _, k := range bagKeys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
	}
	for _, k := range commentKeys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
	}
	c.Status(http.StatusNoContent)
}

// ---- stock ------------------------------------------------------------------------------

// POST /v1/assets/:id/stock {"delta": -2, "reason": "Used in log book #45"}
// Added (+): "cost" (all of them together), "shop" too, see priceInput.
func (s *Server) addStock(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if ac.a.Kind != "part" {
		apiError(c, http.StatusBadRequest, "not_a_part", "Only parts have stock.")
		return
	}
	var in struct {
		Delta    qty.Qty `json:"delta"`
		Reason   string  `json:"reason"`
		DeviceID *int64  `json:"device_id"` // using parts: for this device (optional)
		JobID    int64   `json:"job_id"`    // ...and this job of it (0: none)
		priceInput
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	switch {
	case in.Delta == 0 || in.Delta > maxStock || in.Delta < -maxStock:
		apiError(c, http.StatusBadRequest, "invalid", "Enter how many were added (+) or used (-).")
		return
	case len([]rune(in.Reason)) > 200 || strings.ContainsRune(in.Reason, 0):
		apiError(c, http.StatusBadRequest, "invalid", "The reason can be at most 200 characters.")
		return
	case in.Delta < 0 && (in.Cost != nil || in.Shop != ""):
		apiError(c, http.StatusBadRequest, "invalid", "Only parts added have a price.")
		return
	case in.Cost != nil && ac.w == nil:
		apiError(c, http.StatusBadRequest, "invalid", "Prices belong to a workshop's parts.")
		return
	}
	if msg := in.priceInput.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	var device, job pgtype.Int8
	if in.DeviceID != nil && *in.DeviceID != 0 {
		if in.Delta > 0 || ac.w == nil {
			apiError(c, http.StatusBadRequest, "invalid", "Only parts taken out can go to a device.")
			return
		}
		d, err := s.q.GetWorkshopDevice(ctx, store.GetWorkshopDeviceParams{ID: *in.DeviceID, WorkshopID: pgtype.Int8{Int64: ac.w.ID, Valid: true}})
		if isNotFound(err) {
			apiError(c, http.StatusBadRequest, "unknown_device", "Choose one of this workshop's devices.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		device = pgtype.Int8{Int64: d.ID, Valid: true}
		if job, ok = s.chosenJob(c, assetCtx{a: store.Asset{ID: d.ID, Kind: d.Kind}}, in.JobID); !ok {
			return
		}
	}
	var quantity qty.Qty
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		a, err := q.GetAssetForUpdate(ctx, ac.a.ID) // one change at a time per part
		if err != nil {
			return err
		}
		have := stockOf(a)
		if in.Delta < 0 && have+in.Delta < 0 {
			apiError(c, http.StatusBadRequest, "not_enough",
				fmt.Sprintf("Only %s in stock: you cannot take %s.", have.With(a.Unit), (-in.Delta).With(a.Unit)))
			return errHandled{}
		}
		if have+in.Delta > maxStock {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("Stock can be at most %d.", maxStockQuantity))
			return errHandled{}
		}
		move := store.AddStockMovementParams{
			AssetID: a.ID, Delta: in.Delta, Reason: in.Reason, DeviceID: device, JobID: job, CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
			Shop: in.Shop,
		}
		if in.Cost != nil {
			if move.Cost, move.Currency, err = priceValues(ctx, c, q, ac.w.ID, ac.w.Currency, in.priceInput); err != nil {
				return err
			}
		}
		if _, err := q.AddStockMovement(ctx, move); err != nil {
			return err
		}
		if device.Valid { // the device was worked on just now
			if err := q.TouchAsset(ctx, device.Int64); err != nil {
				return err
			}
		}
		quantity, err = q.ApplyStockDelta(ctx, store.ApplyStockDeltaParams{ID: a.ID, Delta: in.Delta})
		return err
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"quantity": quantity})
}

// ---- photos -----------------------------------------------------------------------------

func tmpAssetPhotoPrefix(assetID int64) string { return fmt.Sprintf("tmp/asset-photo/%d/", assetID) }

// POST /v1/assets/:id/photos/upload {content_type, size} -> a presigned PUT
func (s *Server) presignAssetPhoto(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if !logoTypes[in.ContentType] {
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a PNG, JPEG or WebP photo.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxPhotoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A photo can be at most 15 MB.")
		return
	}
	n, err := s.q.CountAssetPhotos(c.Request.Context(), ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	if n >= maxPhotosPerAsset {
		apiError(c, http.StatusBadRequest, "too_many_photos", fmt.Sprintf("An item can have at most %d photos.", maxPhotosPerAsset))
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpAssetPhotoPrefix(ac.a.ID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// POST /v1/assets/:id/photos {"key": "tmp/asset-photo/<id>/<random>", "caption": "optional"}
func (s *Server) addAssetPhoto(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	var in struct {
		Key     string `json:"key"`
		Caption string `json:"caption"`
	}
	if c.ShouldBindJSON(&in) != nil || !strings.HasPrefix(in.Key, tmpAssetPhotoPrefix(ac.a.ID)) ||
		strings.Contains(in.Key, "..") || len(in.Key) > 200 {
		apiError(c, http.StatusBadRequest, "invalid_key", "Upload the photo first.")
		return
	}
	caption, msg := cleanCaption(in.Caption)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid_caption", msg)
		return
	}
	ctx := c.Request.Context()
	raw, err := s.store.Get(ctx, in.Key, imaging.MaxPhotoBytes)
	if err != nil {
		apiError(c, http.StatusBadRequest, "upload_missing", "The upload did not arrive. Please try again.")
		return
	}
	defer s.deleteQuietly(in.Key)

	photo, err := imaging.ProcessPhoto(raw)
	if err != nil {
		if errors.Is(err, imaging.ErrNotAnImage) || errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrPhotoTooSmall) {
			apiError(c, http.StatusBadRequest, "invalid_image", capitalize(err.Error())+".")
			return
		}
		internalError(c, err)
		return
	}
	base := fmt.Sprintf("assets/%d/%s", ac.a.ID, randomHex(8))
	key, thumbKey := base+".jpg", base+"-thumb.jpg"
	if err := s.putPhoto(ctx, key, thumbKey, photo); err != nil {
		internalError(c, err)
		return
	}
	var added assetPhoto
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // serialise the count check
			return err
		}
		n, err := q.CountAssetPhotos(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxPhotosPerAsset {
			apiError(c, http.StatusBadRequest, "too_many_photos", fmt.Sprintf("An item can have at most %d photos.", maxPhotosPerAsset))
			return errHandled{}
		}
		row, err := q.AddAssetPhoto(ctx, store.AddAssetPhotoParams{
			AssetID: ac.a.ID, Key: key, ThumbKey: thumbKey, Width: int32(photo.Width), Height: int32(photo.Height),
			Caption: caption, CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
		})
		if err != nil {
			return err
		}
		added = assetPhoto(row)
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if err != nil {
		s.deleteQuietly(key)
		s.deleteQuietly(thumbKey)
		if _, handled := err.(errHandled); handled {
			return
		}
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusCreated, assetPhotoResponse{
		ID: added.ID, URL: s.store.URL(key), ThumbURL: s.store.URL(thumbKey), Width: added.Width, Height: added.Height,
		Caption: added.Caption,
	})
}

// PATCH /v1/assets/:id/photos/:photo_id {"caption": "Rear panel: ..."} ("" clears it)
func (s *Server) setAssetPhotoCaption(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	pid, ok := photoIDParam(c)
	if !ok {
		return
	}
	var in struct {
		Caption string `json:"caption"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	caption, msg := cleanCaption(in.Caption)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid_caption", msg)
		return
	}
	n, err := s.q.SetAssetPhotoCaption(c.Request.Context(), store.SetAssetPhotoCaptionParams{ID: pid, AssetID: ac.a.ID, Caption: caption})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"caption": caption})
}

func photoIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("photo_id"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return 0, false
	}
	return id, true
}

// DELETE /v1/assets/:id/photos/:photo_id
func (s *Server) deleteAssetPhoto(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	pid, ok := photoIDParam(c)
	if !ok {
		return
	}
	keys, err := s.q.DeleteAssetPhoto(c.Request.Context(), store.DeleteAssetPhotoParams{ID: pid, AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.deleteQuietly(keys.Key)
	s.deleteQuietly(keys.ThumbKey)
	c.Status(http.StatusNoContent)
}

// POST /v1/assets/:id/photos/:photo_id/cover: show this photo first.
func (s *Server) makeAssetPhotoCover(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	pid, ok := photoIDParam(c)
	if !ok {
		return
	}
	if err := s.q.MoveAssetPhotoFirst(c.Request.Context(), store.MoveAssetPhotoFirstParams{ID: pid, AssetID: ac.a.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// setAssetPhotoOrder takes every photo id of the asset, in the new order;
// the first becomes the cover. A list that misses a photo, repeats one or
// names another asset's is refused, so a stale page cannot scramble it.
func (s *Server) setAssetPhotoOrder(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid", "Send the photo ids in their new order.")
		return
	}
	ctx := c.Request.Context()
	photos, err := s.q.ListAssetPhotos(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	have := make(map[int64]bool, len(photos))
	for _, p := range photos {
		have[p.ID] = true
	}
	seen := make(map[int64]bool, len(in.IDs))
	for _, id := range in.IDs {
		if !have[id] || seen[id] {
			break
		}
		seen[id] = true
	}
	if len(in.IDs) != len(photos) || len(seen) != len(photos) {
		apiError(c, http.StatusConflict, "stale_order", "The photos changed meanwhile. Reload the page and try again.")
		return
	}
	if err := s.q.SetAssetPhotoOrder(ctx, store.SetAssetPhotoOrderParams{Ids: in.IDs, AssetID: ac.a.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- tool units -------------------------------------------------------------------------

// assetSerial is the serial kept on the asset itself: tools keep theirs on
// each unit instead.
func assetSerial(in assetInput) string {
	if in.Kind == "tool" {
		return ""
	}
	return in.Serial
}

func needsAttention(condition string) bool {
	switch condition {
	case "needs_calibration", "partly_working", "broken", "in_repair":
		return true
	}
	return false
}

type unitInput struct {
	Label         string `json:"label"`
	Serial        string `json:"serial"`
	Condition     string `json:"condition"`
	ConditionNote string `json:"condition_note"`
}

func (in *unitInput) clean() string {
	in.Label = strings.TrimSpace(in.Label)
	in.Serial = strings.TrimSpace(in.Serial)
	in.ConditionNote = strings.TrimSpace(in.ConditionNote)
	if in.Condition == "" {
		in.Condition = "working"
	}
	switch {
	case strings.ContainsRune(in.Label+in.Serial+in.ConditionNote, 0):
		return "The text contains characters that cannot be stored."
	case len([]rune(in.Label)) > 60:
		return "A unit's name can be at most 60 characters."
	case len([]rune(in.Serial)) > 80:
		return "A serial number can be at most 80 characters."
	case len([]rune(in.ConditionNote)) > 500:
		return "The note on its condition can be at most 500 characters."
	case !unitConditions[in.Condition]:
		return "Choose a condition."
	}
	return ""
}

// loadTool is loadAsset for the unit endpoints: an editable tool.
func (s *Server) loadTool(c *gin.Context) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return ac, false
	}
	if ac.a.Kind != "tool" {
		apiError(c, http.StatusBadRequest, "not_a_tool", "Only tools have units.")
		return ac, false
	}
	return ac, true
}

func unitIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("unit_id"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Unit not found.")
		return 0, false
	}
	return id, true
}

// POST /v1/assets/:id/units {label, serial, condition, condition_note}
func (s *Server) addAssetUnit(c *gin.Context) {
	ac, ok := s.loadTool(c)
	if !ok {
		return
	}
	var in unitInput
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	var u store.AssetUnit
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // serialise the count check
			return err
		}
		n, err := q.CountAssetUnits(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxUnitsPerTool {
			apiError(c, http.StatusBadRequest, "too_many_units", fmt.Sprintf("A tool can have at most %d units.", maxUnitsPerTool))
			return errHandled{}
		}
		if u, err = q.AddAssetUnit(ctx, store.AddAssetUnitParams{
			AssetID: ac.a.ID, Label: in.Label, Serial: in.Serial, Condition: in.Condition, ConditionNote: in.ConditionNote,
		}); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusCreated, toUnitResponse(u))
}

// PATCH /v1/assets/:id/units/:unit_id (all fields are sent)
func (s *Server) updateAssetUnit(c *gin.Context) {
	ac, ok := s.loadTool(c)
	if !ok {
		return
	}
	uid, ok := unitIDParam(c)
	if !ok {
		return
	}
	var in unitInput
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	u, err := s.q.UpdateAssetUnit(ctx, store.UpdateAssetUnitParams{
		ID: uid, AssetID: ac.a.ID, Label: in.Label, Serial: in.Serial, Condition: in.Condition, ConditionNote: in.ConditionNote,
	})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Unit not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	_ = s.q.TouchAsset(ctx, ac.a.ID)
	s.peopleJSON(c, http.StatusOK, toUnitResponse(u))
}

// DELETE /v1/assets/:id/units/:unit_id (a tool keeps at least one unit)
func (s *Server) deleteAssetUnit(c *gin.Context) {
	ac, ok := s.loadTool(c)
	if !ok {
		return
	}
	uid, ok := unitIDParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil {
			return err
		}
		n, err := q.CountAssetUnits(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n <= 1 {
			apiError(c, http.StatusBadRequest, "last_unit", "A tool has at least one unit. Remove the tool itself instead.")
			return errHandled{}
		}
		deleted, err := q.DeleteAssetUnit(ctx, store.DeleteAssetUnitParams{ID: uid, AssetID: ac.a.ID})
		if err != nil {
			return err
		}
		if deleted == 0 {
			apiError(c, http.StatusNotFound, "not_found", "Unit not found.")
			return errHandled{}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
