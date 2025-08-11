package main

import (
	"bufio"
	"errors"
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
	callback    func(parameter string, c *config) error
}

type config struct {
	next     *string
	prev     *string
	cache    pokecache.Cache
	pokemons map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {
	words := strings.Fields(text)

	for i, word := range words {
		words[i] = strings.ToLower(word)
	}

	return words
}

const baseurl = "https://pokeapi.co/api/v2/"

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

func commandExplore(parameter string, c *config) error {
	if len(parameter) == 0 {
		return errors.New("Must provide a location to explore")
	}
	url := baseurl + "location-area/" + parameter
	data, err := getData(url, &c.cache)
	if err != nil {
		return err
	}

	encounter, err := pokeapi.ParseEncounter(data)
	if err != nil {
		return err
	}

	pokeapi.PrintEncounter(&encounter)

	return nil
}

func commandCatch(parameter string, c *config) error {
	if len(parameter) == 0 {
		return errors.New("Must provide a name of pokemon to catch")
	}
	url := baseurl + "pokemon/" + parameter
	data, err := getData(url, &c.cache)
	if err != nil {
		return err
	}

	pokemon, err := pokeapi.ParsePokemon(data)
	if err != nil {
		return errors.New("Invalid pokemon")
	}
	fmt.Printf("Throwing a Pokeball at %v...\n", parameter)

	cought := pokeapi.CatchPokemon(pokemon)
	if cought {
		fmt.Printf("%v was caught!\n", parameter)
		c.pokemons[parameter] = pokemon
	} else {
		fmt.Printf("%v escaped!\n", parameter)
	}

	return nil
}

func commandInspect(parameter string, c *config) error {
	if len(parameter) == 0 {
		return errors.New("Must provide a name of pokemon to inspect")
	}

	pokemon, has := c.pokemons[parameter]

	if !has {
		fmt.Println("you have not caught that pokemon")
	} else {
		pokeapi.PrintPokemon(&pokemon)
	}

	return nil
}

func commandPokedex(parameter string, c *config) error {
	fmt.Println("Your Pokedex:")
	for _, v := range c.pokemons {
		fmt.Printf(" - %v\n", v.Name)
	}

	return nil
}

func commandMap(parameter string, c *config) error {
	url := ""
	if c.next != nil {
		url = *c.next
	} else {
		url = baseurl + "location-area/"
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

func commandMapBack(parameter string, c *config) error {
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

func commandExit(parameter string, c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(parameter string, c *config) error {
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
		"explore": {
			name:        "explore",
			description: "Explore a given map by name",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a pokemon with name",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inpspect",
			description: "View informaiton about pokemon in dex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List caught pokemons",
			callback:    commandPokedex,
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
	c.pokemons = map[string]pokeapi.Pokemon{}

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		input := cleanInput(scanner.Text())
		parameter := ""
		if len(input) == 0 {
			continue
		}
		if len(input) > 1 {
			parameter = input[1]
		}
		command := input[0]

		fun, ok := getCommands()[command]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := fun.callback(parameter, &c); err != nil {
			fmt.Println(err)
		}
	}
}
