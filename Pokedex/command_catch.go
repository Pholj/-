package main

import (
	"fmt"
	"math/rand"
)

func callbackCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Requires pokemon name")
	}
	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	pokemon, err := cfg.apiClient.GetPokemon(pokemonName)
	if err!= nil {
		fmt.Println("GetPokemon Error:", err)
		return nil
	}

	const threshold = 50
	randNum := rand.Intn(pokemon.BaseExperience)
	if randNum < threshold{
		return fmt.Errorf("%s escaped!\n", pokemonName)
	}

	cfg.Pokedex[pokemonName] = pokemon 
	fmt.Printf("%s was caught!\n", pokemonName)
	return nil
}