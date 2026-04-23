package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)

	// Generate random number between 1 and 100.
	target := random.Intn(100) + 1

	// Welcome message.
	fmt.Println("Welcome to the Guessing Game!")
	fmt.Println("I have chosen a number between 1 and 100")
	fmt.Println("Can you guess what is it?")
	var guess int
	for {
	fmt.Print("Guess a number: ")
	fmt.Scanln(&guess)
		if guess < target {
			fmt.Println("Guess a big number")
		}else if guess > target {
			fmt.Println("Guess a small number")
		}else if guess == target {
			fmt.Println("The number is correct! You win!")
			break
		}else {
			fmt.Println("Invalid number!")
			fmt.Println("Please enter a number!")
		}
	}
}
