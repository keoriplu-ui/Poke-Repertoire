package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/recuperation/trainer"
)

func TestRecuperationDresseur() {
	dresseurs, err := trainer.Recuperation_Dresseur()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, dresseur := range dresseurs {
		fmt.Println(dresseur)
	}
}
