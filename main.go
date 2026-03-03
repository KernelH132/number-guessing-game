package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	random_number := rand.Intn(100) + 1

	fmt.Println("Welcome to Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println("You have 5 chances to guess the correct number.")

	for chance := 1; chance <= 5; chance++ {
		fmt.Print("Enter a guess: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		guess, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("That's not a valid number!")
			chance--
			continue
		}

		if guess == random_number {
			fmt.Printf("Congratulations! You guessed the correct number in %d attempt(s).\n", chance)
			return
		} else if guess > random_number {
			fmt.Printf("Incorrect! The number is less than %d\n", guess)
		} else {
			fmt.Printf("Incorrect! The number is greater than %d\n", guess)
		}

		if chance == 5 {
			fmt.Printf("\nGame Over! The number was %d. Better luck next time!\n", random_number)
		}
	}
}
