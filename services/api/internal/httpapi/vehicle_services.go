package httpapi

// The trades of a vehicle: kinds of service that only vehicles have. A
// service of one of these is for vehicles, whatever else its workshop does
// (the database's service_of_a_vehicle says the same).

import "slices"

// vehicleServiceCategories in the order the forms offer them.
var vehicleServiceCategories = []string{"bodywork", "paint", "engine", "electrical", "upholstery", "machining"}

// serviceCategoriesFor: the kinds of service there are in a field of work
// ("" or both: every one).
func serviceCategoriesFor(field string) []string {
	if field == fieldElectronics {
		return serviceCategories
	}
	return slices.Concat(vehicleServiceCategories, serviceCategories)
}
