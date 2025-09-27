package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"pokedex/internal"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func([]string) error
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Locations struct {
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

type Config struct {
	next     string
	previous string
}

type Pokemon struct {
	Name           string `json:"name"`
	Height         int    `json:"height"`
	Weight         int    `json:"Weight"`
	BaseExperience int    `json:"base_experience"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		}
	}
	Types []struct {
		Type struct {
			Name string `json:"name"`
		}
	}
}

type PokemonsInArea struct {
	PokemonEncounters []struct {
		Pokemon Pokemon `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func main() {
	config := Config{
		next:     "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		previous: "",
	}
	cache := internal.NewCache(5 * time.Second)
	dex := internal.NewPokeDex()
	scanner := bufio.NewScanner(os.Stdin)
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback: func(s []string) error {
				return commandExit()
			},
		},
		"help": {
			name:        "help",
			description: "Display a help message",
			callback: func(s []string) error {
				return commandHelp()
			},
		},
		"map": {
			name:        "map",
			description: "Display the locations",
			callback: func(s []string) error {
				commandMap(&config, false, cache)
				return nil
			},
		},
		"mapb": {
			name:        "map back",
			description: "Display previous locations",
			callback: func(s []string) error {
				commandMap(&config, true, cache)
				return nil
			},
		},
		"explore": {
			name:        "explore",
			description: "Explores location to find all pokemons",
			callback: func(s []string) error {
				commandExplore(s[0], cache)
				return nil
			},
		},
		"catch": {
			name:        "catch",
			description: "Catches pokemon",
			callback: func(s []string) error {
				commandCatch(s[0], dex)
				return nil
			},
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught pokemon",
			callback: func(s []string) error {
				commandInspect(s[0], dex)
				return nil
			},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists down all caught pokemons",
			callback: func(_ []string) error {
				commandPokedex(dex)
				return nil
			},
		},
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		command, ok := commands[words[0]]
		commandArgs := words[1:]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(commandArgs)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func cleanInput(text string) []string {
	words := strings.Fields(text)
	for i, w := range words {
		words[i] = strings.ToLower(strings.TrimSpace(w))
	}
	return words
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	helpInfo := `Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`
	fmt.Println(helpInfo)
	return nil
}

func commandMap(config *Config, back bool, cache *internal.Cache) {
	url := config.next
	if back && config.previous != "" {
		url = config.previous
	} else if back {
		fmt.Println("No locations")
		return
	}
	data, found := cache.Get(url)
	if found {
		next, previous, ok := unmarshalLocationArea(data)
		if ok {
			config.next = next
			config.previous = previous
		}
		return
	}
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Cannot get locations", url)
		return
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Cannot get locations")
	}
	defer res.Body.Close()
	next, previous, ok := unmarshalLocationArea(body)

	if ok {
		cache.Add(url, body)
		config.next = next
		config.previous = previous
	}
}

func commandExplore(area string, cache *internal.Cache) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", area)
	data, found := cache.Get(url)
	if found {
		unmarshalPokemons(data, area)
		return
	}
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("No pokemons found")
	}
	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if err != nil {
		fmt.Println("No pokemons found")
	}
	unmarshalPokemons(body, area)
}

func commandCatch(name string, dex internal.Pokedex) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", name)
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("No Pokemon found with name: ", name)
	}
	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if err != nil {
		fmt.Println("No Pokemon found with name: ", name)
	}
	p := Pokemon{}
	err = json.Unmarshal(body, &p)
	if err != nil {
		fmt.Println("No Pokemon found with name: ", name)
	}
	min, max := float64(p.BaseExperience)/4.0, float64(p.BaseExperience)
	chance := (rand.Float64() * (max - min)) + min
	if chance > float64(p.BaseExperience)/2 {
		fmt.Printf("%s was caught!\n", name)
		newPokemon := transformPokemonResponse(p)
		dex.Add(newPokemon)
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
}

func commandInspect(name string, dex internal.Pokedex) {
	p, found := dex.Get(name)
	if !found {
		fmt.Println("you have not caught that pokemon")
		return
	}
	fmt.Println("Name: ", p.Name)
	fmt.Println("Height: ", p.Height)
	fmt.Println("Weight: ", p.Weight)
	fmt.Println("Stats:")
	for k, v := range p.Stats {
		fmt.Printf(" -%s: %d\n", k, v)
	}
	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Println(" - ", t)
	}
}

func commandPokedex(dex internal.Pokedex) {
	fmt.Println("Your Pokedex:")
	for k := range dex.Pokemons {
		fmt.Println(" - ", k)
	}
}

// unitilies
func unmarshalLocationArea(data []byte) (string, string, bool) {
	locations := Locations{}
	err := json.Unmarshal(data, &locations)
	if err != nil {
		fmt.Println("Cannot get locations")
		return "", "", false
	}
	for _, r := range locations.Results {
		fmt.Println(r.Name)
	}
	return locations.Next, locations.Previous, true
}

func unmarshalPokemons(data []byte, area string) {
	pokemonsInArea := &PokemonsInArea{}
	err := json.Unmarshal(data, &pokemonsInArea)
	if err != nil {
		fmt.Println("No pokemons found")
		return
	}
	fmt.Println("Exploring ", area, "...")
	fmt.Println("Found Pokemon:")
	for _, p := range pokemonsInArea.PokemonEncounters {
		fmt.Println(" - ", p.Pokemon.Name)
	}
}

func transformPokemonResponse(p Pokemon) internal.Pokemon {
	internalPokemon := internal.Pokemon{}
	internalPokemon.Name = p.Name
	internalPokemon.Height = p.Height
	internalPokemon.Weight = p.Weight
	internalPokemon.Stats = map[string]int{}
	internalPokemon.Types = []string{}
	for _, s := range p.Stats {
		internalPokemon.Stats[s.Stat.Name] = s.BaseStat
	}
	for _, t := range p.Types {
		internalPokemon.Types = append(internalPokemon.Types, t.Type.Name)
	}
	return internalPokemon
}
