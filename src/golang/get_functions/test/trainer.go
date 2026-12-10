package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/get_functions/trainer"
)

func Test_get_trainers() {
	dresseurs, err := get_trainer.Get_trainers()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, dresseur := range dresseurs {
		fmt.Println(dresseur)
	}
}
