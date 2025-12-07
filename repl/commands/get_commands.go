package commands

import "github.com/akashigamedev/pokedex/internal/pokeapi"

type Config struct {
	Pokedex          map[string]pokeapi.Pokemon
	PokeapiClient    pokeapi.Client
	NextLocationsURL *string
	PrevLocationsURL *string
}

type cliCommand struct {
	Name        string
	Description string
	Callback    func(cfg *Config, args ...string) error
}

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"map": {
			Name:        "map",
			Description: "Get the next page of locations",
			Callback:    commandMapf,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Get the previous page of locations",
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore <location_name>",
			Description: "explore a location",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch <pokemon_name>",
			Description: "Attempt to catch a pokemon",
			Callback:    commandCatch,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
	}
}
