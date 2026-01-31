package main

import("fmt")

func commandInspect(cfg *config, args ...string) error{
	if len(args) != 1 {
		return fmt.Errorf("inspect command requires exactly one argument: pokemon name\n")
	}
	pokemonName := args[0]
	pokemon, ok := cfg.Pokedex[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon\n")
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %s\n", pokemon.Height)
	fmt.Printf("Weight: %s\n", pokemon.Weight)
	for _, stat := range pokemon.Stats{
		fmt.Printf("- %s: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	return nil
}