package bdgeoinfo_test

import (
	"math"
	"testing"

	geo "github.com/iamtashanto/bd-geo-info-go"
)

func TestHierarchy(t *testing.T) {
	divisions := geo.GetLocationTree()
	districts, upazilas, unions := 0, 0, 0
	for _, division := range divisions {
		districts += len(division.Districts)
		for _, district := range division.Districts {
			if district.DivisionID != division.ID {
				t.Fatalf("district %s belongs to the wrong division", district.ID)
			}
			upazilas += len(district.Upazilas)
			for _, upazila := range district.Upazilas {
				if upazila.DistrictID != district.ID {
					t.Fatalf("upazila %s belongs to the wrong district", upazila.ID)
				}
				unions += len(upazila.Unions)
			}
		}
	}
	if len(divisions) != 8 || districts != 64 || upazilas != 610 || unions != 4568 {
		t.Fatalf("unexpected snapshot counts: %d %d %d %d", len(divisions), districts, upazilas, unions)
	}
	if got := len(geo.GetPostCodes(geo.PostCodeFilter{})); got != 1355 {
		t.Fatalf("got %d postal office rows", got)
	}
	available := geo.GetDivisions()
	available[0].Name = "Invalid"
	if geo.GetDivisions()[0].Name == "Invalid" {
		t.Fatal("caller mutated the shared snapshot")
	}
	if got := geo.GetUnions("missing"); len(got) != 0 {
		t.Fatalf("invalid upazila returned %v", got)
	}
}

func TestSearch(t *testing.T) {
	for _, check := range []struct {
		query, name string
		kind        geo.LocationType
	}{
		{"Ｄｈａｋａ", "Dhaka", geo.DivisionType},
		{"ঢাকা", "Dhaka", geo.DistrictType},
		{"Chittagong", "Chattagram", geo.DivisionType},
		{"Cumilla", "Comilla", geo.DistrictType},
	} {
		got := geo.FindLocation(check.query, check.kind)
		if got == nil || got.Name != check.name {
			t.Errorf("query %q returned %+v", check.query, got)
		}
	}
	postCode := geo.FindLocation("1205", geo.PostCodeType)
	if postCode == nil || postCode.PostCode != "1205" {
		t.Fatalf("unexpected postal lookup: %+v", postCode)
	}
	if got := geo.GetPostCodes(geo.PostCodeFilter{District: "ঢাকা", Code: "1205"}); len(got) != 1 {
		t.Fatalf("unexpected district postal lookup: %+v", got)
	}
	if got := geo.SearchLocations("Dhaka", geo.SearchFilter{DistrictID: "1"}); len(got) != 0 {
		t.Fatalf("unexpected out-of-district result: %+v", got)
	}
	if got := geo.SearchLocations("?", geo.SearchFilter{}); len(got) != 0 {
		t.Fatalf("punctuation matched a location: %+v", got)
	}
}

func TestAddress(t *testing.T) {
	address := geo.Address{
		Division: "2", District: "1", Upazila: "1", Union: "1", PostCode: "3530", Street: " Road 27 ",
	}
	if got := geo.FormatAddress(address, "en"); got != "Road 27, Subil, Debidwar, Comilla-3530, Chattagram" {
		t.Errorf("unexpected address %q", got)
	}
	if got := geo.FormatAddress(address, "bn"); got != "Road 27, সুবিল, দেবিদ্বার, কুমিল্লা-3530, চট্টগ্রাম" {
		t.Errorf("unexpected Bangla address %q", got)
	}
	if validation := geo.ValidateAddress(address); !validation.Valid {
		t.Errorf("known address failed validation: %+v", validation)
	}
	if validation := geo.ValidateAddress(geo.Address{Division: "Chittagong", District: "কুমিল্লা"}); !validation.Valid {
		t.Errorf("bilingual address failed validation: %+v", validation)
	}
	if validation := geo.ValidateAddress(geo.Address{Division: "3", Union: "1"}); validation.Errors["union"] == "" {
		t.Errorf("wrong parent was accepted: %+v", validation)
	}
	if validation := geo.ValidateAddress(geo.Address{District: "1", PostCode: "1205"}); validation.Errors["post_code"] == "" {
		t.Errorf("wrong postal code was accepted: %+v", validation)
	}
	if geo.ValidatePostCode("1205\n") {
		t.Error("accepted a postcode with trailing characters")
	}
}

func TestPlacesAndDistance(t *testing.T) {
	places := geo.GetPlaces(geo.PlaceFilter{Query: "কুয়াকাটা", Limit: 1})
	if len(places) != 1 || places[0].Name != "Kuakata" {
		t.Fatalf("unexpected Bangla place result: %+v", places)
	}
	if got := geo.GetPlaces(geo.PlaceFilter{Kind: "beach", Limit: 500}); len(got) != 5 {
		t.Fatalf("got %d beach rows", len(got))
	}
	if got := geo.GetPlaces(geo.PlaceFilter{UpazilaID: "1", DistrictID: "47"}); len(got) != 0 {
		t.Fatalf("got out-of-district places: %+v", got)
	}
	dhaka := geo.Coordinates{Latitude: 23.8103, Longitude: 90.4125}
	chattogram := geo.Coordinates{Latitude: 22.3569, Longitude: 91.7832}
	if got := geo.DistanceBetween(dhaka, chattogram); math.Abs(got-213.95) > 0.1 {
		t.Errorf("unexpected distance %.4f", got)
	}
	if got := geo.FindNearestLocation(dhaka, geo.DistrictType); got == nil || got.Name != "Dhaka" {
		t.Errorf("unexpected nearest district %+v", got)
	}
	if got := geo.FindNearestLocation(geo.Coordinates{Latitude: 91}); got != nil {
		t.Errorf("invalid coordinates returned %+v", got)
	}
}
