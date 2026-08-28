package main

import (
	"time"

	"github.com/emreh773/pkedexcli/internal/pokeapi"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: client,
		pokedex:       make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
