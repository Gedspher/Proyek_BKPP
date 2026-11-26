package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var x string

	fmt.Print("Masukkan Jawaban Anda (Gunting, Batu, Kertas)\n")
	fmt.Scan(&x)

	opponent := []string{
		"Gunting",
		"Batu",
		"Kertas",
	}

	picked := opponent[rand.Intn(len(opponent))]
	fmt.Println("Your opponent picked: ", picked)

	if x == "Gunting" && picked == "Kertas" {
		fmt.Println("You Win!")
	} else if x == "Batu" && picked == "Gunting" {
		fmt.Println("You Win!")
	} else if x == "Kertas" && picked == "Batu" {
		fmt.Println("You Win!")
	} else if x == picked {
		fmt.Println("Draw!")
	} else {
		fmt.Println("You Lose!")
	}
}
