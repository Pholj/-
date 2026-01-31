package main

import ("fmt"
		"github.com/Pholj/pokedexcli/pokeapi"
		"time"
		"errors")

func commandMapf(cfg *config, args ...string) error {
	newcli := pokeapi.NewClient(10*time.Second)
	locations, err := newcli.GetLocations(cfg.NextURL)
	if err!= nil {
		fmt.Println("GetLocations Error:", err)
		return nil
	}

	for lo := range locations.Results {
		fmt.Println("- " + locations.Results[lo].Name)
	}
	cfg.NextURL = locations.Next
	cfg.PrevURL = locations.Previous

	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.PrevURL == nil {
		return errors.New("no previous page")
	}

	newcli := pokeapi.NewClient(10*time.Second)
	locations, err := newcli.GetLocations(cfg.PrevURL)
	if err!= nil {
		fmt.Println("GetLocations Error:", err)
		return nil
	}

	for lo := range locations.Results {
		fmt.Println("- " + locations.Results[lo].Name)
	}
	cfg.NextURL = locations.Next
	cfg.PrevURL = locations.Previous

	return nil
}
