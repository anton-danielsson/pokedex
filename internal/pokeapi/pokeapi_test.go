package pokeapi

import (
	"testing"
)

const locationJson = `
{
    "count": 1089,
    "next": "https://pokeapi.co/api/v2/location-area?offset=20&limit=20",
    "previous": null,
    "results": [
        {
            "name": "canalave-city-area",
            "url": "https://pokeapi.co/api/v2/location-area/1/"
        },
        {
            "name": "eterna-city-area",
            "url": "https://pokeapi.co/api/v2/location-area/2/"
        }
    ]
}
`

func TestParseLocation(t *testing.T) {
	locations, err := ParseLocations([]byte(locationJson))
	if err != nil {
		t.Errorf("Expected json to parse without errors, got %e", err)
	}
	if locations.Count != 1089 {
		t.Errorf("Unexpected count")
	}
	if *locations.Next != "https://pokeapi.co/api/v2/location-area?offset=20&limit=20" {
		t.Errorf("Next has unexpected value")
	}
	if len(locations.Results) != 2 {
		t.Errorf("Expecte 2 locations, got %v", len(locations.Results))
	}
	if locations.Results[0].Name != "canalave-city-area" {
		t.Errorf("Area parsed incorrectly")
	}
}
