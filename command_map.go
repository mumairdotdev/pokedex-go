package main

import (
	"errors"
	"fmt"
)

func commandMapf(cfg *config, args []string) error {
	locationAreas, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationAreas.Next
	cfg.previousLocationsURL = locationAreas.Previous

	for _, area := range locationAreas.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandMapb(cfg *config, args []string) error {
	if cfg.previousLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	locationAreas, err := cfg.pokeapiClient.ListLocations(cfg.previousLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationAreas.Next
	cfg.previousLocationsURL = locationAreas.Previous

	for _, area := range locationAreas.Results {
		fmt.Println(area.Name)
	}
	return nil
}
