package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"pokedex_REPL/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, string) error
}

type Config struct {
	Next     string
	Previous string
	cac      *pokecache.Cache
	poke_ind map[string]Pokemon
}

var cmds map[string]cliCommand
var cfg *Config

func init() {
	cmds = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "see list of all the Pokémon located",
			callback:    commandExp,
		},
		"catch": {
			name:        "catch",
			description: "to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect a Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "prints a list of all the names of the Pokemon you havw caught",
			callback:    commandPkd,
		},
	}

	cfg = &Config{
		Next:     "https://pokeapi.co/api/v2/location-area",
		Previous: "",
		cac:      pokecache.NewCache(100 * time.Millisecond),
		poke_ind: make(map[string]Pokemon),
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		commandName := input[0] // Take first word as command
		cmd, exists := cmds[commandName]
		if !exists {
			fmt.Println("Unknown command")
		} else {
			arg1 := ""
			if len(input) >= 2 {
				arg1 = input[1]
			}
			err := cmd.callback(cfg, arg1)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		}
	}
}

func commandExit(config *Config, arg1 string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	config.Previous = "exit"
	os.Exit(0)
	return nil
}

func commandHelp(config *Config, arg1 string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	config.Previous = "help"
	for k, v := range cmds {
		fmt.Printf("%v: %v\n", k, v.description)
	}
	return nil
}

func commandMap(config *Config, arg1 string) error {
	url := config.Next

	var loc_area LocationArea
	var data []byte

	val, ok := config.cac.Get(url)
	if ok {
		data = val
	} else {
		res, err := http.Get(url)

		if err != nil {
			return err
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		config.cac.Add(url, data)

	}

	if err := json.Unmarshal(data, &loc_area); err != nil {
		return err
	}

	config.Previous = loc_area.Previous
	config.Next = loc_area.Next

	logLocArea(loc_area.Results)

	return nil

}

func commandMapb(config *Config, arg1 string) error {
	url := config.Previous
	if url == "" {
		fmt.Println("Already on the first page!")
		return nil
	}

	var loc_area LocationArea
	var data []byte

	val, ok := config.cac.Get(url)
	if ok {
		data = val
	} else {
		res, err := http.Get(url)

		if err != nil {
			return err
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		config.cac.Add(url, data)

	}

	if err := json.Unmarshal(data, &loc_area); err != nil {
		return err
	}

	config.Previous = loc_area.Previous
	config.Next = loc_area.Next

	logLocArea(loc_area.Results)

	return nil

}

func commandExp(config *Config, arg1 string) error {
	fmt.Printf("Exploring %v...\n", arg1)
	url := "https://pokeapi.co/api/v2/location-area/" + arg1

	var poke_loc_area PokeLocationArea
	var data []byte

	val, ok := config.cac.Get(url)
	if ok {
		data = val
	} else {
		res, err := http.Get(url)

		if err != nil {
			return err
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		config.cac.Add(url, data)

	}

	if err := json.Unmarshal(data, &poke_loc_area); err != nil {
		return err
	}

	logPokeLocArea(poke_loc_area)

	return nil

}

func commandCatch(config *Config, arg1 string) error {
	fmt.Printf("Throwing a Pokeball at %v...\n", arg1)
	url := "https://pokeapi.co/api/v2/pokemon/" + arg1

	var poke Pokemon
	var data []byte

	val, ok := config.cac.Get(url)
	if ok {
		data = val
	} else {
		res, err := http.Get(url)

		if err != nil {
			return err
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		config.cac.Add(url, data)

	}

	if err := json.Unmarshal(data, &poke); err != nil {
		return err
	}

	isCaught := catchPoke(poke)

	if isCaught {
		config.poke_ind[arg1] = poke
		fmt.Printf("%s was caught!\n", arg1)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", arg1)
	}

	return nil
}

func commandInspect(config *Config, arg1 string) error {
	poke, ok := config.poke_ind[arg1]
	if !ok {
		fmt.Println("you have not caught that pokemon")
	} else {
		printPokeInpec(poke)
	}
	return nil
}

func commandPkd(config *Config, arg1 string) error {
	fmt.Println("Your Pokedex:")
	for k, _ := range config.poke_ind {
		fmt.Print(" - ")
		fmt.Println(k)
	}
	return nil
}

func catchPoke(poke Pokemon) bool {
	baseExp := poke.BaseExperience
	n := rand.Intn(baseExp)
	chance := 0.4
	if float64(n) < chance*float64(baseExp) {
		return true
	}
	return false
}

func cleanInput(text string) []string {
	str := strings.ToLower(text)
	str = strings.TrimSpace(str)
	if str == "" { // Handle empty string case
		return []string{}
	}
	result := strings.Split(str, " ")
	// Filter out empty strings from multiple spaces
	filtered := make([]string, 0)
	for _, word := range result {
		if word != "" {
			filtered = append(filtered, word)
		}
	}
	return filtered
}
