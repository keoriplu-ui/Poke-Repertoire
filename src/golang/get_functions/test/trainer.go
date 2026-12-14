package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/get_functions/trainer"
)

//Test_get_trainers affiche le résultat de la récupération de tous les dresseurs
func Test_get_trainers() {
	dresseurs, err := get_trainer.Get_trainers()
	if err != "" {
		fmt.Println(err)
		fmt.Println("B")
		return
	}
	for _, dresseur := range dresseurs {
		fmt.Println(dresseur)
	}
}
