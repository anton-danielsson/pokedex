package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	next *string
	prev *string
}

func cleanInput(text string) []string {
	words := strings.Fields(text)

	for i, word := range words {
		words[i] = strings.ToLower(word)
	}

	return words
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

func commandMap(c *config) error {
	if c.next != nil {
		return printLocations(*c.next, c)
	} else {
		return printLocations("https://pokeapi.co/api/v2/location/", c)
	}
}

func commandMapBack(c *config) error {
	if c.prev != nil {
		return printLocations(*c.prev, c)
	} else {
		return printLocations("https://pokeapi.co/api/v2/location/", c)
	}
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for k, command := range getCommands() {
		fmt.Printf("%v: %v\n", k, command.description)
	}
	return nil
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Next map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Prev map",
			callback:    commandMapBack,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}
	return commands
}

type pokeLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	c := config{}

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}
		command := input[0]

		fun, ok := getCommands()[command]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := fun.callback(&c); err != nil {
			fmt.Println(err)
		}
	}
}
