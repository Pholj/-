package main

import ("github.com/Pholj/pokedexcli/pokeapi"
		"time")

type config struct {
	apiClient pokeapi.Client
	NextURL   *string
	PrevURL   *string
	Pokedex	  map[string]pokeapi.Pokemon
}

func main() {
	cfg := &config{
		apiClient: pokeapi.NewClient(time.Second * 10),
		Pokedex: make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
