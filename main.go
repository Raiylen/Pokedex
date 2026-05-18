package main

import (
	"time"
	"github.com/raiylen/pokedex/internal/pokeapi"
)

func main() {
	pokeConfig := pokeapi.NewConfig(time.Minute*5) 
	cfg := &settings {
		pokeapiConfig:	pokeConfig,
		caughtPokemon: map[string]pokeapi.Pokemon{},
	}
	startRepl(cfg)
}
