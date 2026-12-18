package bdgeoinfo

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// LocationType identifies an administrative or postal search result.
type LocationType string

const (
	DivisionType LocationType = "division"
	DistrictType LocationType = "district"
	UpazilaType  LocationType = "upazila"
	UnionType    LocationType = "union"
	PostCodeType LocationType = "postcode"
)

// Location is a result with administrative context and an English path.
type Location struct {
	ID          string
	Type        LocationType
	Name        string
	BanglaName  string
	DivisionID  string
	DistrictID  string
	UpazilaID   string
	PostCode    string
	PostOffice  string
	Coordinates *Coordinates
	Path        []string
}

// SearchFilter restricts result types and area. A zero limit defaults to 20.
type SearchFilter struct {
	Types      []LocationType
	DivisionID string
	DistrictID string
	Limit      int
}

type indexedLocation struct {
	location Location
	terms    [3]string
}

func coordinatesOf(area Area) *Coordinates {
	lat, latErr := strconv.ParseFloat(area.Latitude, 64)
	lon, lonErr := strconv.ParseFloat(area.Longitude, 64)
	if latErr != nil || lonErr != nil {
		return nil
	}
	return &Coordinates{Latitude: lat, Longitude: lon}
}

func administrative(area Area, kind LocationType, path []string, division, district, upazila string) Location {
	return Location{
		ID: area.ID, Type: kind, Name: area.Name, BanglaName: area.BanglaName,
		DivisionID: division, DistrictID: district, UpazilaID: upazila,
		Path: path, Coordinates: coordinatesOf(area),
	}
}

var searchIndex = sync.OnceValue(func() []indexedLocation {
	var index []indexedLocation
	add := func(location Location) {
		index = append(index, indexedLocation{
			location: location,
			terms:    [3]string{alias(location.Name), alias(location.BanglaName), alias(location.ID)},
		})
	}

	divisionNames, districtNames := map[string]string{}, map[string]string{}
	for _, division := range GetLocationTree() {
		divisionNames[division.ID] = division.Name
		add(administrative(division.Area, DivisionType, []string{division.Name}, "", "", ""))
		for _, district := range division.Districts {
			districtNames[district.ID] = district.Name
			add(administrative(district.Area, DistrictType,
				[]string{division.Name, district.Name}, division.ID, "", ""))
			for _, upazila := range district.Upazilas {
				add(administrative(upazila.Area, UpazilaType,
					[]string{division.Name, district.Name, upazila.Name}, division.ID, district.ID, ""))
				for _, union := range upazila.Unions {
					add(administrative(union, UnionType,
						[]string{division.Name, district.Name, upazila.Name, union.Name},
						division.ID, district.ID, upazila.ID))
				}
			}
		}
	}
	for _, office := range postCodes() {
		var path []string
		for _, name := range []string{divisionNames[office.DivisionID], districtNames[office.DistrictID], office.Upazila, office.PostOffice} {
			if name != "" {
				path = append(path, name)
			}
		}
		add(Location{
			ID: office.Code, Type: PostCodeType, Name: office.PostOffice, BanglaName: office.PostOffice,
			DivisionID: office.DivisionID, DistrictID: office.DistrictID,
			PostCode: office.Code, PostOffice: office.PostOffice, Path: path,
		})
	}
	return index
})

func copyLocation(location Location) Location {
	location.Path = slices.Clone(location.Path)
	if location.Coordinates != nil {
		point := *location.Coordinates
		location.Coordinates = &point
	}
	return location
}

func rank(terms [3]string, query string) int {
	if slices.Contains(terms[:], query) {
		return 0
	}
	result := -1
	for _, term := range terms {
		if strings.HasPrefix(term, query) {
			return 1
		}
		if strings.Contains(term, query) {
			result = 2
		}
	}
	return result
}

// SearchLocations finds English and Bangla names, IDs and postal codes.
func SearchLocations(query string, filter SearchFilter) []Location {
	query = alias(query)
	if query == "" || filter.Limit < 0 {
		return nil
	}
	limit := filter.Limit
	if limit == 0 {
		limit = 20
	}

	type match struct {
		location Location
		rank     int
	}
	var matches []match
	for _, entry := range searchIndex() {
		location := entry.location
		if filter.Types != nil && !slices.Contains(filter.Types, location.Type) {
			continue
		}
		if filter.DivisionID != "" && location.DivisionID != filter.DivisionID &&
			(location.Type != DivisionType || location.ID != filter.DivisionID) {
			continue
		}
		if filter.DistrictID != "" && location.DistrictID != filter.DistrictID &&
			(location.Type != DistrictType || location.ID != filter.DistrictID) {
			continue
		}
		if score := rank(entry.terms, query); score >= 0 {
			matches = append(matches, match{location, score})
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(len(a.location.Path), len(b.location.Path)),
			cmp.Compare(strings.ToLower(a.location.Name), strings.ToLower(b.location.Name)))
	})
	result := make([]Location, 0, min(limit, len(matches)))
	for _, entry := range matches[:min(limit, len(matches))] {
		result = append(result, copyLocation(entry.location))
	}
	return result
}

// FindLocation returns the highest-ranked result, or nil.
func FindLocation(query string, types ...LocationType) *Location {
	results := SearchLocations(query, SearchFilter{Types: types, Limit: 1})
	if len(results) == 0 {
		return nil
	}
	return &results[0]
}
