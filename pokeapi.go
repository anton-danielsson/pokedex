package main

import (
	"encoding/json"
	"fmt"
	"io"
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
	data, hasCache := c.cache.Get(url)

	if !hasCache {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Get failed with: %e", err)
		}
		defer res.Body.Close()
		newData, err := io.ReadAll(res.Body)

		if err != nil {
			return fmt.Errorf("Failed to read body: %e", err)
		}
		c.cache.Add(url, newData)
		data = newData
	}

	locations := pokeLocation{}

	if err := json.Unmarshal(data, &locations); err != nil {
		return fmt.Errorf("json decode failed with: %e", err)
	}

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}

	c.next = locations.Next
	c.prev = locations.Previous

	return nil
}
