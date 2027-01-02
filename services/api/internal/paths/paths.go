// Package paths is where things live on the site, for links in
// notifications, emails and answers.
package paths

import "strconv"

// Section is where an item's page lives: repairs (devices), projects, tools
// or parts.
func Section(kind string) string {
	switch kind {
	case "device":
		return "repairs"
	case "project":
		return "projects"
	case "part":
		return "parts"
	}
	return "tools"
}

// Item is an item's page.
func Item(slug, kind string, id int64) string {
	return "/w/" + slug + "/" + Section(kind) + "/" + strconv.FormatInt(id, 10)
}

// Entry is a logbook entry's own page.
func Entry(slug, kind string, item, entry int64) string {
	return Item(slug, kind, item) + "/log/" + strconv.FormatInt(entry, 10)
}

// Model is a model's page: vehicles have their own, so a radio and a car of
// the same name are two models, and so are two generations of a car
// (generationKey "": the page that lists them).
func Model(field, brandKey, modelKey, generationKey string) string {
	page := Brand(field, brandKey) + "/" + modelKey
	if generationKey != "" {
		page += "/" + generationKey
	}
	return page
}

// Brand is the page with a brand's models.
func Brand(field, brandKey string) string {
	if field == "vehicle" {
		return "/models/vehicles/" + brandKey
	}
	return "/models/" + brandKey
}
