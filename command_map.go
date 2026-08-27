package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	locs, err := cfg.pokeapiClient.GetLocationAreas(cfg.nextMap)
	if err != nil {
		return err
	}
	cfg.nextMap = locs.Next
	if locs.Previous == nil {
		cfg.prevMap = ""
	} else {
		cfg.prevMap = *locs.Previous
	}
	for _, loc := range locs.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.prevMap == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	locs, err := cfg.pokeapiClient.GetLocationAreas(cfg.prevMap)
	if err != nil {
		return err
	}
	cfg.nextMap = locs.Next
	if locs.Previous == nil {
		cfg.prevMap = ""
	} else {
		cfg.prevMap = *locs.Previous
	}
	for _, loc := range locs.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a location name")
	}
	locationName := args[0]
	apok, err := cfg.pokeapiClient.GetAreaPokemon(locationName)
	if err != nil {
		return err
	}
	fmt.Println("Exploring " + locationName + "...")
	fmt.Println("Found Pokemon:")
	for _, encounter := range apok.PokemonEncounters {
		fmt.Println(" - " + encounter.Pokemon.Name)
	}
	return nil
}
