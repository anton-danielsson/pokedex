package pokeapi

import (
	"encoding/json"
	"fmt"
)

type PokeLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func PrintLocations(locations *PokeLocation) {
	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
}

func ParseLocations(data []byte) (locations PokeLocation, err error) {
	if err = json.Unmarshal(data, &locations); err != nil {
		return
	}

	return
}
