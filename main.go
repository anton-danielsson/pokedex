package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"pokedexcli/internal/pokeapi"
	"pokedexcli/internal/pokecache"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	next  *string
	prev  *string
	cache pokecache.Cache
}

func cleanInput(text string) []string {
	words := strings.Fields(text)

	for i, word := range words {
		words[i] = strings.ToLower(word)
	}

	return words
}

func getData(url string, c *pokecache.Cache) (data []byte, err error) {
	data, hasCache := c.Get(url)

	if !hasCache {
		res, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("Get failed with: %e", err)
		}
		defer res.Body.Close()
		newData, err := io.ReadAll(res.Body)

		if err != nil {
			return nil, fmt.Errorf("Failed to read body: %e", err)
		}
		c.Add(url, newData)
		data = newData
	}

	return data, nil
}

func commandMap(c *config) error {
	url := ""
	if c.next != nil {
		url = *c.next
	} else {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	data, err := getData(url, &c.cache)
	if err != nil {
		return err
	}

	locs, err := pokeapi.ParseLocations(data)
	if err != nil {
		return err
	}

	c.prev = locs.Previous
	c.next = locs.Next
	pokeapi.PrintLocations(&locs)

	return err
}

func commandMapBack(c *config) error {
	if c.prev != nil {
		data, err := getData(*c.prev, &c.cache)
		locs, err := pokeapi.ParseLocations(data)
		if err != nil {
			return err
		}
		c.prev = locs.Previous
		c.next = locs.Next
		pokeapi.PrintLocations(&locs)
		return err
	} else {
		fmt.Println("you're on the first page")
		c.next = nil
		return nil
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

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	c := config{}

	c.cache = *pokecache.NewCache(7 * time.Second)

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
