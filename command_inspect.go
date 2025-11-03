package main

import (
	"fmt"
	"errors"
)

func commandInspect(cfg *config, args []string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	inspectTarget := args[0]
	pokemon, caught := cfg.caughtPokemon[inspectTarget]
	if caught {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Printf("Stats:\n")
		for _, stat := range pokemon.Stats{
			fmt.Printf(" - %s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Printf("Types:\n")
		for _, types := range pokemon.Types{
			fmt.Printf(" - %s\n", types.Type.Name)
		}
		return nil
	} else {
		return errors.New("you have not caught this pokemon")
	}
}