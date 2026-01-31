package main

import (
	"fmt"
)

func callbackExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("explore command requires exactly one argument: location area name")
	}
	locationAreaName := args[0] 


	locationAreas, err := cfg.apiClient.GetLocationArea(locationAreaName)
	if err!= nil {
		fmt.Println("GetLocations Error:", err)
		return nil
	}
	fmt.Printf("Pokemon in %s\n", locationAreaName)
	for _, pok := range locationAreas.PokemonEncounters {
		fmt.Println("- " + pok.Pokemon.Name)
	}
	return nil
}