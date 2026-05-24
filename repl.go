package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/AlukardArch/pokedexcli/internal/pokecache"
)

func cleanInput(text string) []string {
	input := strings.ToLower(text)
	return strings.Fields(input)
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}

		cmd, ok := getCommands()[words[0]]
		if ok {
			if err := cmd.callback(cfg, words[1:]...); err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, value := range getCommands() {
		fmt.Printf("%s: %s\n", value.name, value.description)
	}
	return nil
}

func commandMap(cfg *config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if cfg.Next != nil {
		url = *cfg.Next
	}
	var data []byte
	var location LocationAreasResponse
	if cachedData, ok := cfg.cache.Get(url); ok {
		data = cachedData
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close() //nolint:errcheck
		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		cfg.cache.Add(url, data)
	}
	if err := json.Unmarshal(data, &location); err != nil {
		return err
	}

	for _, item := range location.Results {
		fmt.Println(item.Name)
	}
	cfg.Next = location.Next
	cfg.Previous = location.Previous
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url := *cfg.Previous
	var data []byte
	var location LocationAreasResponse
	if cachedData, ok := cfg.cache.Get(url); ok {
		data = cachedData
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close() //nolint:errcheck
		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		cfg.cache.Add(url, data)
	}

	if err := json.Unmarshal(data, &location); err != nil {
		return err
	}
	for _, item := range location.Results {
		fmt.Println(item.Name)
	}
	cfg.Next = location.Next
	cfg.Previous = location.Previous

	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("you must provide a location name")
	}
	url := "https://pokeapi.co/api/v2/location-area/" + args[0]
	var data []byte
	var pokemonList PokemonList
	if cachedData, ok := cfg.cache.Get(url); ok {
		data = cachedData
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close() //nolint:errcheck
		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		cfg.cache.Add(url, data)
	}
	if err := json.Unmarshal(data, &pokemonList); err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", args[0])
	fmt.Println("Found Pokemon:")
	for _, pokemon := range pokemonList.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "List of pokemon inhibiting specific area",
			callback:    commandExplore,
		},
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	Previous *string `json:"previous"`
	Next     *string `json:"next"`
	cache    *pokecache.Cache
}

type LocationAreasResponse struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonList struct {
	PokemonEncounters []Encounter `json:"pokemon_encounters"`
}

type Encounter struct {
	Pokemon Monster `json:"pokemon"`
}

type Monster struct {
	Name string `json:"name"`
}
