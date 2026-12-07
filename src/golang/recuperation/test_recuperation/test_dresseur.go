package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/recuperation/recuperation_dresseur"
)

func TestRecuperationDresseur() {
	dresseurs, err := recuperation_dresseur.Recuperation_Dresseur()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, dresseur := range dresseurs {
		fmt.Println(dresseur)
	}
}