package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type pokeLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func printLocations(url string, c *config) error {
	res, err := http.Get(url)

	if err != nil {
		return fmt.Errorf("Get failed with: %e", err)
	}
	defer res.Body.Close()

	locations := pokeLocation{}

	if err := json.NewDecoder(res.Body).Decode(&locations); err != nil {
		return fmt.Errorf("json decode failed with: %e", err)
	}

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}

	c.next = locations.Next
	c.prev = locations.Previous

	return nil
}
