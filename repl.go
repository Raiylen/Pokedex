package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"
	"errors"
	"math/rand"
//	"time"
	"github.com/raiylen/pokedex/internal/pokeapi"
//	"github.com/raiylen/pokedex/internal/pokecache"
)

type settings struct {
	pokeapiConfig			pokeapi.Config
	caughtPokemon			map[string]pokeapi.Pokemon
	nextLocationsURL	*string
	prevLocationsURL	*string
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

func startRepl(cfg *settings) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		cmd := input[0]
		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}

		command, exists := getCommands()[cmd]
		if exists {
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("unkown command")
			continue
		}
	}
}

type cliCommand struct {
	name				string
	description	string
	callback		func(*settings, ...string) error
}

func getCommands() map[string]cliCommand {
	return  map[string]cliCommand {
		"exit": {
			name:					"exit",
			description:	"Exit the Pokedex",
			callback:			commandExit,
		},
		"help": {
			name:					"help",
			description:	"Displays a help message",
			callback:			commandHelp,
		},
		"map": {
			name:					"map",
			description:	"Get the next page of locations",
			callback:			commandMap,
		},
		"mapb": {
			name:					"mapb",
			description:	"Get the previous page of locations",
			callback:			commandMapb,
		},
		"explore": {
			name:					"explore <location_name>",
			description:	"Explore a location",
			callback:			commandExplore,
		},
		"catch": {
			name:					"catch <pokemon_name>",
			description:	"Attempt to catch a pokemon",
			callback:			commandCatch,
		},
		"inspect": {
			name:					"inspect <pokemon_name>",
			description:	"View details about a caught Pokemon",
			callback:			commandInspect,
		},
		"pokedex": {
			name:					"pokedex",
			description:	"See all the pokemon you've caught",
			callback:			commandPokedex,
		},
	}
}

func commandExit(cfg *settings, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *settings, args ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMap(cfg *settings, args ...string) error {
	res, err := cfg.pokeapiConfig.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Previous

	for _, loc := range res.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *settings, args ...string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	res, err := cfg.pokeapiConfig.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Previous

	for _, loc := range res.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *settings, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	res, err := cfg.pokeapiConfig.GetArea(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Explopring %s...\n", res.Name)
	fmt.Println("Found Pokemon: ")
	for _, enc := range res.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *settings, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	pokemon, err := cfg.pokeapiConfig.GetPokemon(args[0])
	if err != nil {
		return err
	}

	res := rand.Intn(pokemon.BaseExperience)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if res > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)

	cfg.caughtPokemon[pokemon.Name] = pokemon
	return nil
}

func commandInspect(cfg *settings,  args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	pokemon, ok := cfg.caughtPokemon[args[0]]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Println(" -", typeInfo.Type.Name)
	}
	return nil
}

func commandPokedex(cfg *settings, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, p := range cfg.caughtPokemon {
		fmt.Printf(" -%s\n", p.Name)
	}
	return nil
}
