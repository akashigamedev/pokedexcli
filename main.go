package main

import (
	"time"

	"github.com/akashigamedev/pokedex/internal/pokeapi"
	"github.com/akashigamedev/pokedex/repl"
	"github.com/akashigamedev/pokedex/repl/commands"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := &commands.Config{
		Pokedex:       make(map[string]pokeapi.Pokemon),
		PokeapiClient: pokeClient,
	}
	repl.StartRepl(cfg)
}
