package main

import("fmt")

func commandPokedex(cfg *config, args ...string) error{
	if len(args) != 0 {
		return fmt.Errorf("Pokedex command requires exactly 0 arguments")
	}
	if len(cfg.Pokedex) == 0{
		return fmt.Errorf("Empty Pokedex broke boi!\n")
	}

	for _, pokemon := range cfg.Pokedex{
		fmt.Printf("%s\n", pokemon.Name)
	}

	return nil
}