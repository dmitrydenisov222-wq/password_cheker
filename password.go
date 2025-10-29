package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Enter a password at least 6 characters long") // Ask the user to enter a password
	reader := bufio.NewReader(os.Stdin)
	for { // Create a loop for repeated checks
		pass_str, _ := reader.ReadString('\n')
		pass_str = strings.TrimSpace(pass_str)

		if len(pass_str) == 0 { // Check that the password is not empty
			fmt.Println("Password cannot be empty")
			continue
		}

		if len(pass_str) < 6 { // Check that the password is long enough
			fmt.Println("Password must be at least 6 characters")
			continue
		}

		if !strings.ContainsAny(pass_str, "0123456789") { // Check that the password contains at least one digit
			fmt.Println("Password must contain at least one digit")
			continue
		}

		if !strings.ContainsAny(pass_str, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") { // Check that the password contains at least one letter
			fmt.Println("Password must contain at least one letter")
			continue
		} else {
			fmt.Println("Password accepted!")
			break // Exit the loop when all conditions are met
		}
	}
}
