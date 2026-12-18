// Package bdgeoinfo provides offline Bangladesh geography in Bangla and English.
package bdgeoinfo

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
)

//go:embed data/*.json
var snapshot embed.FS

func load[T any](name string) T {
	data, err := snapshot.ReadFile("data/" + name)
	if err != nil {
		panic(fmt.Errorf("bdgeoinfo: read embedded data %s: %w", name, err))
	}
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		panic(fmt.Errorf("bdgeoinfo: decode embedded data %s: %w", name, err))
	}
	return result
}

// Area is a named administrative unit with its upstream IDs.
type Area struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	BanglaName string `json:"bn_name"`
	DivisionID string `json:"division_id,omitempty"`
	DistrictID string `json:"district_id,omitempty"`
	UpazilaID  string `json:"upazilla_id,omitempty"`
	Latitude   string `json:"lat,omitempty"`
	Longitude  string `json:"long,omitempty"`
	URL        string `json:"url,omitempty"`
}

// Label returns the Bangla name for "bn" and the English name otherwise.
func (area Area) Label(language string) string {
	if language == "bn" {
		return area.BanglaName
	}
	return area.Name
}

// PostCode is a postal office and its district, upazila name and code.
type PostCode struct {
	DivisionID string `json:"division_id"`
	DistrictID string `json:"district_id"`
	Upazila    string `json:"upazila"`
	PostOffice string `json:"postOffice"`
	Code       string `json:"postCode"`
}

// PostCodeFilter applies all nonempty filters.
type PostCodeFilter struct {
	DivisionID string
	District   string
	Upazila    string
	Code       string
}

type divisionFile struct {
	Divisions []Area `json:"divisions"`
}
type districtFile struct {
	Districts []Area `json:"districts"`
}
type postalFile struct {
	PostCodes []PostCode `json:"postcodes"`
}

var divisions = sync.OnceValue(func() []Area { return load[divisionFile]("bd-divisions.json").Divisions })
var districts = sync.OnceValue(func() []Area { return load[districtFile]("bd-districts.json").Districts })
var upazilas = sync.OnceValue(func() map[string][]Area { return load[map[string][]Area]("bd-upazilas.json") })
var unions = sync.OnceValue(func() map[string][]Area { return load[map[string][]Area]("unions.json") })
var postCodes = sync.OnceValue(func() []PostCode { return load[postalFile]("bd-postcodes.json").PostCodes })

// GetDivisions returns all divisions.
func GetDivisions() []Area { return slices.Clone(divisions()) }

// GetDistricts returns all districts for an empty division ID.
func GetDistricts(divisionID string) []Area {
	if divisionID == "" {
		return slices.Clone(districts())
	}
	var result []Area
	for _, district := range districts() {
		if district.DivisionID == divisionID {
			result = append(result, district)
		}
	}
	return result
}

// GetUpazilas returns upazilas in a district.
func GetUpazilas(districtID string) []Area { return slices.Clone(upazilas()[districtID]) }

// GetUnions returns unions in an upazila.
func GetUnions(upazilaID string) []Area { return slices.Clone(unions()[upazilaID]) }

// GetPostCodes returns postal office entries. District can be an ID or name.
func GetPostCodes(filter PostCodeFilter) []PostCode {
	if filter == (PostCodeFilter{}) {
		return slices.Clone(postCodes())
	}
	var districtIDs []string
	if filter.District != "" {
		query := alias(filter.District)
		for _, district := range districts() {
			if query == district.ID || query == alias(district.Name) || query == alias(district.BanglaName) {
				districtIDs = append(districtIDs, district.ID)
			}
		}
	}
	query := foldName(filter.Upazila)
	var result []PostCode
	for _, office := range postCodes() {
		if (filter.DivisionID == "" || office.DivisionID == filter.DivisionID) &&
			(filter.District == "" || slices.Contains(districtIDs, office.DistrictID)) &&
			(filter.Upazila == "" || foldName(office.Upazila) == query) &&
			(filter.Code == "" || office.Code == filter.Code) {
			result = append(result, office)
		}
	}
	return result
}

// ValidatePostCode checks for exactly four ASCII digits.
func ValidatePostCode(code string) bool {
	return len(code) == 4 && strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

// DivisionBranch holds a division and its districts.
type DivisionBranch struct {
	Area
	Districts []DistrictBranch
}

// DistrictBranch holds a district and its upazilas.
type DistrictBranch struct {
	Area
	Upazilas []UpazilaBranch
}

// UpazilaBranch holds an upazila and its unions.
type UpazilaBranch struct {
	Area
	Unions []Area
}

// GetLocationTree returns the division, district, upazila and union hierarchy.
func GetLocationTree() []DivisionBranch {
	result := make([]DivisionBranch, 0, len(divisions()))
	for _, division := range divisions() {
		branch := DivisionBranch{Area: division}
		for _, district := range GetDistricts(division.ID) {
			child := DistrictBranch{Area: district}
			for _, upazila := range upazilas()[district.ID] {
				child.Upazilas = append(child.Upazilas, UpazilaBranch{
					Area: upazila, Unions: GetUnions(upazila.ID),
				})
			}
			branch.Districts = append(branch.Districts, child)
		}
		result = append(result, branch)
	}
	return result
}
