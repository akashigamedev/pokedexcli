package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/akashigamedev/pokedex/repl/commands"
)

func StartRepl(cfg *commands.Config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		command, exists := commands.GetCommands()[commandName]
		if exists {
			err := command.Callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	textTrim := strings.TrimSpace(text)

	parts := strings.Fields(textTrim)

	var words []string
	for _, word := range parts {
		words = append(words, strings.ToLower(word))
	}

	return words
}
