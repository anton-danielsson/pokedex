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

type PokeEncounter struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int           `json:"chance"`
				ConditionValues []interface{} `json:"condition_values"`
				MaxLevel        int           `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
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

func ParseEncounter(data []byte) (encounter PokeEncounter, err error) {
	if err = json.Unmarshal(data, &encounter); err != nil {
		return
	}

	return
}
