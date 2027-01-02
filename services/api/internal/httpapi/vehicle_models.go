package httpapi

// A vehicle's model by generation: an E30 and an E36 are both a BMW 325i and
// have little in common on the lift, so each generation is a model of its own,
// with its own page (/models/vehicles/bmw/325i/e30). The model's page lists
// them, the years they are from and the engines they have, as the vehicles on
// a09f say them, and adds up only the vehicles that do not say which one they
// are.

import (
	"cmp"
	"context"
	"slices"
	"time"

	"a09f/api/internal/store"
)

const maxModelEngines = 30

// modelEngine is an engine some of a model's vehicles have.
type modelEngine struct {
	Code     string `json:"code"`
	Vehicles int32  `json:"vehicles"`
}

type modelGeneration struct {
	Generation    string        `json:"generation"`
	GenerationKey string        `json:"generation_key"`
	Repairs       int32         `json:"repairs"`
	Projects      int32         `json:"projects"`
	Fixed         int32         `json:"fixed"`
	YearFrom      int32         `json:"year_from,omitempty"`
	YearTo        int32         `json:"year_to,omitempty"`
	Engines       []modelEngine `json:"engines"`
	UpdatedAt     time.Time     `json:"updated_at"`
	CoverThumbURL *string       `json:"cover_thumb_url"`
}

// withGenerations adds a vehicle model's generations and engines: those of
// one generation on its page, all of them on the model's.
func (s *Server) withGenerations(ctx context.Context, out *modelResponse, of modelOf, viewer int64) error {
	if of.field != fieldVehicle {
		return nil
	}
	brand, model := pgText(of.brand), pgText(of.model)
	rows, err := s.q.ModelGenerations(ctx, store.ModelGenerationsParams{BrandKey: brand, ModelKey: model, Viewer: viewer})
	if err != nil {
		return err
	}
	engines, err := s.q.ModelEngines(ctx, store.ModelEnginesParams{BrandKey: brand, ModelKey: model, Viewer: viewer})
	if err != nil {
		return err
	}
	out.Engines = enginesOf(engines, func(generation string) bool { return of.generation == "" || generation == of.generation })
	out.Generations = make([]modelGeneration, 0, len(rows))
	for _, r := range rows {
		g := modelGeneration{Generation: r.Generation, GenerationKey: r.GenerationKey, Repairs: r.Repairs, Projects: r.Projects, Fixed: r.Fixed, YearFrom: r.YearFrom, YearTo: r.YearTo,
			UpdatedAt: r.UpdatedAt, Engines: enginesOf(engines, func(generation string) bool { return generation == r.GenerationKey })}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			g.CoverThumbURL = &u
		}
		out.Generations = append(out.Generations, g)
	}
	return nil
}

// enginesOf counts the engines of some generations together, the most common
// first. Each is written as where it is written most.
func enginesOf(rows []store.ModelEnginesRow, in func(generation string) bool) []modelEngine {
	out := []modelEngine{}
	at := map[string]int{}
	for _, r := range rows { // the most used spelling comes first
		if !in(r.GenerationKey) {
			continue
		}
		if i, ok := at[r.EngineKey]; ok {
			out[i].Vehicles += r.Vehicles
			continue
		}
		at[r.EngineKey] = len(out)
		out = append(out, modelEngine{Code: r.Code, Vehicles: r.Vehicles})
	}
	slices.SortStableFunc(out, func(a, b modelEngine) int {
		return cmp.Or(cmp.Compare(b.Vehicles, a.Vehicles), cmp.Compare(a.Code, b.Code))
	})
	return out[:min(len(out), maxModelEngines)]
}
