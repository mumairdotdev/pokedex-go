package main

import (
	"time"
	"github.com/mumairdotdev/pokedexcli-go/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(10 * time.Second)
	cfg := &config{
		commands: getCommands(),
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}