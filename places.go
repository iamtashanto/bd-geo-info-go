package bdgeoinfo

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// PlacesAttribution credits the GeoNames CC BY 4.0 data and upstream additions.
const PlacesAttribution = "Place names and coordinates from GeoNames (https://www.geonames.org/), CC BY 4.0, supplemented by bd-geo-info. Some Bangla names are transliterated."

// Place is a named settlement or landmark with a district and optional upazila.
type Place struct {
	Name       string
	BanglaName string
	Kind       string
	Coordinates
	DistrictID string
	UpazilaID  string
}

// PlaceFilter restricts place lookups. A zero limit defaults to 50.
type PlaceFilter struct {
	Query      string
	UpazilaID  string
	DistrictID string
	Kind       string
	Limit      int
}

type placeRow struct {
	name, bangla, kind string
	point              Coordinates
}

func (row *placeRow) UnmarshalJSON(data []byte) error {
	var fields []json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	values := []any{&row.name, &row.bangla, &row.kind, &row.point.Latitude, &row.point.Longitude}
	if len(fields) != len(values) {
		return fmt.Errorf("invalid place row: expected %d columns", len(values))
	}
	for index, target := range values {
		if err := json.Unmarshal(fields[index], target); err != nil {
			return err
		}
	}
	return nil
}

type placesFile struct {
	ByUpazila  map[string][]placeRow `json:"byUpazila"`
	ByDistrict map[string][]placeRow `json:"byDistrict"`
}

var places = sync.OnceValue(func() placesFile { return load[placesFile]("bd-places.json") })

// GetPlaces finds villages, towns, markets, islands, beaches, and areas.
func GetPlaces(filter PlaceFilter) []Place {
	query := foldName(filter.Query)
	if filter.Limit < 0 || (strings.TrimSpace(filter.Query) != "" && query == "") {
		return nil
	}
	limit := filter.Limit
	if limit == 0 {
		limit = 50
	}
	limit = min(limit, 500)
	kind := strings.ToUpper(filter.Kind)

	type match struct {
		place  Place
		rank   int
		length int
	}
	var matches []match
	take := func(rows []placeRow, district, upazila string) {
		for _, row := range rows {
			if kind != "" && kind != row.kind {
				continue
			}
			score := 0
			if query != "" {
				score = rank([3]string{foldName(row.name), foldName(row.bangla)}, query)
				if score < 0 {
					continue
				}
			}
			matches = append(matches, match{
				place: Place{
					Name: row.name, BanglaName: cmp.Or(row.bangla, row.name), Kind: row.kind,
					Coordinates: row.point, DistrictID: district, UpazilaID: upazila,
				},
				rank: score, length: utf8.RuneCountInString(row.name),
			})
		}
	}

	data := places()
	for _, district := range districts() {
		if filter.DistrictID != "" && filter.DistrictID != district.ID {
			continue
		}
		for _, upazila := range upazilas()[district.ID] {
			if filter.UpazilaID == "" || filter.UpazilaID == upazila.ID {
				take(data.ByUpazila[upazila.ID], district.ID, upazila.ID)
			}
		}
		if filter.UpazilaID == "" {
			take(data.ByDistrict[district.ID], district.ID, "")
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.length, b.length),
			cmp.Compare(strings.ToLower(a.place.Name), strings.ToLower(b.place.Name)))
	})
	result := make([]Place, 0, min(limit, len(matches)))
	for _, entry := range matches[:min(limit, len(matches))] {
		result = append(result, entry.place)
	}
	return result
}
