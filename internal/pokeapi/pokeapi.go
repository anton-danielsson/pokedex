package pokeapi

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

type Pokemon struct {
	BaseExperience         int    `json:"base_experience"`
	Height                 int    `json:"height"`
	ID                     int    `json:"id"`
	IsDefault              bool   `json:"is_default"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Name                   string `json:"name"`
	Order                  int    `json:"order"`
	Stats                  []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

type PokeLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type PokeEncounter struct {
	ID       int `json:"id"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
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

func PrintEncounter(encounter *PokeEncounter) {
	fmt.Printf("Exploring %v...\n", encounter.Location.Name)
	fmt.Println("Found Pokemon:")
	for _, e := range encounter.PokemonEncounters {
		fmt.Printf(" - %v\n", e.Pokemon.Name)
	}
}

func ParseEncounter(data []byte) (e PokeEncounter, err error) {
	if err = json.Unmarshal(data, &e); err != nil {
		return
	}

	return
}

func CatchPokemon(p Pokemon) (caught bool) {
	roll := int(rand.Float64() * 300.0)
	if p.BaseExperience < roll {
		return true
	}
	return false
}

func ParsePokemon(data []byte) (p Pokemon, err error) {
	if err = json.Unmarshal(data, &p); err != nil {
		return
	}

	return
}

func PrintPokemon(p *Pokemon) {
	fmt.Printf("Name: %v\n", p.Name)
	fmt.Printf("Weight: %v\n", p.Height)
	fmt.Printf("Height: %v\n", p.Weight)
	fmt.Println("Stats:")
	for _, stat := range p.Stats {
		fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %v\n", t.Type.Name)
	}
}
