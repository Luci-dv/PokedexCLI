package main

import (
	"fmt"
)

func commandExplore(cfg *config, args []string) error {
	if len(args) != 1 {
		fmt.Println("usage: explore <area-name>")
		return nil
	}
	area := args[0]
	fmt.Printf("Exploring %s...\n", area)

	resp, err := cfg.pokeapiClient.GetLocationsArea(area)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, enc := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}