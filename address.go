package bdgeoinfo

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Address uses the upstream IDs when formatted and accepts names when validated.
type Address struct {
	Division string `json:"division,omitempty"`
	District string `json:"district,omitempty"`
	Upazila  string `json:"upazila,omitempty"`
	Union    string `json:"union,omitempty"`
	PostCode string `json:"post_code,omitempty"`
	Street   string `json:"street,omitempty"`
}

// Validation contains field-specific errors for a supplied address.
type Validation struct {
	Valid  bool
	Errors map[string]string
}

type addressArea struct {
	kind  LocationType
	value string
}

func (address Address) areas() [4]addressArea {
	return [4]addressArea{
		{DivisionType, address.Division}, {DistrictType, address.District},
		{UpazilaType, address.Upazila}, {UnionType, address.Union},
	}
}

func matchesParent(area, parent Location) bool {
	switch parent.Type {
	case DivisionType:
		return area.DivisionID == parent.ID
	case DistrictType:
		return area.DistrictID == parent.ID
	case UpazilaType:
		return area.UpazilaID == parent.ID
	default:
		return true
	}
}

func joinParts(parts []string, separator string) string {
	return strings.Join(slices.DeleteFunc(parts, func(value string) bool { return value == "" }), separator)
}

// FormatAddress formats a complete or partial address using administrative IDs.
// An invalid area or relationship returns an empty string.
func FormatAddress(address Address, language string) string {
	labels := map[LocationType]string{}
	var parent Location
	for _, area := range address.areas() {
		if area.value == "" {
			continue
		}
		entries := searchIndex()
		i := slices.IndexFunc(entries, func(entry indexedLocation) bool {
			return entry.location.Type == area.kind && entry.location.ID == area.value
		})
		if i < 0 || !matchesParent(entries[i].location, parent) {
			return ""
		}
		parent = entries[i].location
		labels[area.kind] = parent.Name
		if language == "bn" {
			labels[area.kind] = parent.BanglaName
		}
	}
	district := joinParts([]string{labels[DistrictType], strings.TrimSpace(address.PostCode)}, "-")
	return joinParts([]string{strings.TrimSpace(address.Street), labels[UnionType], labels[UpazilaType], district, labels[DivisionType]}, ", ")
}

// ValidateAddress checks exact administrative IDs or names, hierarchy and postcodes.
func ValidateAddress(address Address) Validation {
	errors := map[string]string{}
	var parent Location
	for _, area := range address.areas() {
		value := strings.TrimSpace(area.value)
		if value == "" {
			continue
		}
		query := alias(value)
		matched := false
		found := false
		for _, entry := range searchIndex() {
			location := entry.location
			if location.Type != area.kind || !slices.Contains(entry.terms[:], query) {
				continue
			}
			found = true
			if matchesParent(location, parent) {
				parent = location
				matched = true
				break
			}
		}
		switch {
		case !found:
			errors[string(area.kind)] = fmt.Sprintf("unknown %s: %s", area.kind, value)
		case !matched:
			errors[string(area.kind)] = fmt.Sprintf("%s does not belong to %s", area.kind, parent.Name)
		}
	}

	if strings.TrimSpace(address.PostCode) != "" {
		if message := postalError(address.PostCode, parent); message != "" {
			errors["post_code"] = message
		}
	}
	return Validation{Valid: len(errors) == 0, Errors: errors}
}

func postalError(code string, parent Location) string {
	if !ValidatePostCode(code) {
		return "postcode must contain exactly 4 digits"
	}
	offices := GetPostCodes(PostCodeFilter{Code: code})
	if len(offices) == 0 {
		return fmt.Sprintf("unknown postcode: %s", code)
	}
	divisionID, districtID := parent.DivisionID, parent.DistrictID
	switch parent.Type {
	case DivisionType:
		divisionID = parent.ID
	case DistrictType:
		districtID = parent.ID
	}
	for _, office := range offices {
		if (divisionID == "" || office.DivisionID == divisionID) &&
			(districtID == "" || office.DistrictID == districtID) {
			return ""
		}
	}
	return "postcode does not belong to the selected area"
}

// Coordinates is a point in decimal degrees.
type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// DistanceBetween returns the great-circle distance in kilometers.
func DistanceBetween(a, b Coordinates) float64 {
	const radians = math.Pi / 180
	lat := math.Sin((b.Latitude - a.Latitude) * radians / 2)
	lon := math.Sin((b.Longitude - a.Longitude) * radians / 2)
	arc := lat*lat + lon*lon*math.Cos(a.Latitude*radians)*math.Cos(b.Latitude*radians)
	return 12742 * math.Asin(math.Sqrt(min(1, max(0, arc))))
}

// FindNearestLocation returns the closest representative district or division or nil.
func FindNearestLocation(coordinates Coordinates, types ...LocationType) *Location {
	if math.IsNaN(coordinates.Latitude) || math.IsNaN(coordinates.Longitude) ||
		math.Abs(coordinates.Latitude) > 90 || math.Abs(coordinates.Longitude) > 180 {
		return nil
	}
	best := math.Inf(1)
	var nearest *Location
	for _, entry := range searchIndex() {
		location := entry.location
		if location.Coordinates == nil || (len(types) != 0 && !slices.Contains(types, location.Type)) {
			continue
		}
		distance := DistanceBetween(coordinates, *location.Coordinates)
		if distance < best {
			best = distance
			result := copyLocation(location)
			nearest = &result
		}
	}
	return nearest
}
