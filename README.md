# BD Geo Info for Go

Offline Bangladesh geography, place names and postal codes in Bangla and English. The Go module embeds the six original data files from [bd-geo-info 5.3.2 for npm](https://www.npmjs.com/package/bd-geo-info/v/5.3.2). It supports Go 1.26 and later.

```sh
go get github.com/iamtashanto/bd-geo-info-go@latest
```

```go
package main

import (
    "fmt"

    geo "github.com/iamtashanto/bd-geo-info-go"
)

func main() {
    dhaka := geo.FindLocation("ঢাকা", geo.DistrictType)
    if dhaka != nil {
        fmt.Println(dhaka.Path)
        for _, area := range geo.GetUpazilas(dhaka.ID) {
            fmt.Println(area.Label("bn"))
        }
    }

    offices := geo.GetPostCodes(geo.PostCodeFilter{District: "Dhaka", Code: "1205"})
    places := geo.GetPlaces(geo.PlaceFilter{Query: "কুয়াকাটা", Limit: 1})
    fmt.Println(offices, places)
}
```

| API | Use |
| --- | --- |
| `GetDivisions`, `GetDistricts`, `GetUpazilas`, `GetUnions` | Traverse administrative areas by upstream IDs, with `Area.Label("bn")` for Bangla. |
| `GetLocationTree` | Read the complete geographical hierarchy. |
| `GetPostCodes` | Find postal offices by division ID, district ID or name, upazila name or code. |
| `SearchLocations`, `FindLocation` | Search bilingual names, aliases, area IDs or postal codes. |
| `GetPlaces` | Find villages, towns, markets, islands, beaches and areas by name, kind or parent area. |
| `FormatAddress`, `ValidateAddress`, `ValidatePostCode` | Format and validate addresses and postcodes. Use administrative IDs when formatting. |
| `DistanceBetween`, `FindNearestLocation` | Calculate kilometers or find the nearest district or division. |

[Official packages and examples](https://bdgeoinfo.tashanto.com/packages) · [Data and downloads](https://bdgeoinfo.tashanto.com/data)

## Data and attribution

See the [December 2026 data audit](https://github.com/iamtashanto/bd-geo-info/blob/main/audit/2026-12-18.md) for sources, corrections and known coverage gaps.

The snapshot includes 8 divisions, 64 districts, 610 subdistrict records, including 503 official upazilas, 4,568 unions, 1,355 postal entries and 49,831 named places. IDs come from the upstream dataset. Credit [GeoNames](https://www.geonames.org/) under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) when displaying named places. Some Bangla place names are transliterated. The package code is MIT-licensed.

## Development

Run `go test -race ./...` and `go vet ./...`.
