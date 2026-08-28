package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}
	pokemonName := args[0]

	poke, err := cfg.pokeapiClient.GetPokemonInfo(pokemonName)
	if err != nil {
		return err
	}

	fmt.Println("Throwing a Pokeball at " + poke.Name + "...")
	catchChance := rand.Intn(100) + 1 // Random number between 1 and 100
	if catchChance > poke.Experience/10 {
		cfg.pokedex[poke.Name] = poke
		fmt.Printf("%s was caught!\n", poke.Name)
	} else {
		fmt.Printf("%s escaped!\n", poke.Name)
	}
	return nil
}

func commandInspect(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}
	pokemonName := args[0]

	poke, exists := cfg.pokedex[pokemonName]
	if !exists {
		return fmt.Errorf("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\n", poke.Name)
	fmt.Printf("Height: %d\n", poke.Height)
	fmt.Printf("Weight: %d\n", poke.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range poke.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, t := range poke.Types {
		fmt.Printf("  -%s\n", t.Type.Name)
	}
	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("You have not caught any pokemon yet.")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for name := range cfg.pokedex {
		fmt.Printf("  -%s\n", name)
	}
	return nil
}
