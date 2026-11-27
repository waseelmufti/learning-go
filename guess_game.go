package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

func main() {

	fmt.Println("I picked the number between 1 to 100. Can you guess it?")

	secretNumber := rand.IntN(100) + 1
	attempts := 0

	for {
		fmt.Println("Enter your guess: ")

		var input string
		_, err :=fmt.Scan(&input)

		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}

		input = strings.TrimSpace(input)
		guess, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}

		attempts++

		if guess < secretNumber {
			fmt.Println("Too low! Try again.")
		} else if guess > secretNumber {
			fmt.Println("Too high! Try again.")
		} else {
			fmt.Printf("Congratulations! You guessed the number in %v attempts.\n", attempts)
			break
		}
	}
}