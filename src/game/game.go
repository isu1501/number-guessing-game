package game

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type Game struct {
	targetNumber int
	maxAttempts  int
	attemptsUsed int
}

func SelectDifficulty() int {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nSelect a difficulty level:")
		fmt.Println("1.Easy (10 attempts)")
		fmt.Println("2.Medium (5 attempts)")
		fmt.Println("3.Hard (3 attempts)")
		fmt.Print("Enter your choice: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			return 10
		case "2":
			return 5
		case "3":
			return 3
		default:
			fmt.Println("Invalid choice. Please enter 1, 2 or 3.")
		}
	}
}

func NewGame(maxAttempts int) *Game {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return &Game{
		targetNumber: r.Intn(100) + 1,
		maxAttempts:  maxAttempts,
		attemptsUsed: 0,
	}
}

func (g *Game) Play() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("The computer has selected a number between 1 and 100.")
	fmt.Printf("You have %d attempts. Good luck!\n\n", g.maxAttempts)

	for g.attemptsUsed < g.maxAttempts {
		fmt.Print("Enter your guess:")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		guess, err := strconv.Atoi(input)
		if err != nil || guess < 1 || guess > 100 {
			fmt.Println("Please enter a valid number between 1 and 100.")
			continue
		}

		g.attemptsUsed++

		if guess == g.targetNumber {
			fmt.Printf("\n Congratulations! You guessed the number in %d attempts!\n", g.attemptsUsed)
			return
		}

		if guess < g.targetNumber {
			fmt.Println("Too low! Try again.")
		} else {
			fmt.Println("Too high! Try again.")
		}

		fmt.Printf("Remaining attempts: %d\n", g.maxAttempts-g.attemptsUsed)
	}

	fmt.Printf("\n Game over! You've used all attempts.\n")
	fmt.Printf("The correct number was: %d\n", g.targetNumber)
}
