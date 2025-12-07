package commands

import "fmt"

func commandPokedex(cfg *Config, _ ...string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.Pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}

	return nil
}
