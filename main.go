package main

import (
	"bufio"
	"fmt"
	"number-guessing-game/src/game"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to the number guessing game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println("Can you guess it?")

	for {
		maxattempts := game.SelectDifficulty()
		game := game.NewGame(maxattempts)
		game.Play()

		fmt.Printf("\nDo you want to play again? (y/n): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		if input == "n" {
			fmt.Println("Thank you for playing! Goodbye!")
			break
		}
	}
}
