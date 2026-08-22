package main

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/mumairdotdev/pokedexcli-go/internal/pokeapi"
)

func commandCatch(cfg *config, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: catch <pokemon_name>")
	}

	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	if pokemon.BaseExperience <= 0 || rand.Intn(pokemon.BaseExperience) < 50 {
		if cfg.pokedex == nil {
			cfg.pokedex = make(map[string]pokeapi.Pokemon)
		}
		cfg.pokedex[pokemon.Name] = pokemon
		fmt.Printf("%s was caught!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s escaped!\n", pokemon.Name)
	return nil
}
