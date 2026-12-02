package utils

import (
	"fmt"
	"strings"
)

func GreetUsers(conferenceName string, conferenceTickets int, remainingTickets uint8) {
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n",
		conferenceTickets, remainingTickets)
	fmt.Println("Book your tickets here")
}

func GetUserInput() (string, string, string, uint8, error) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint8

	fmt.Print("Enter your firstname: ")
	_, err := fmt.Scan(&firstName)
	if err != nil {
		fmt.Println("Error reading firstname:", err)
		return "", "", "", 0, err
	}

	fmt.Print("Enter your lastname: ")
	_, err = fmt.Scan(&lastName)
	if err != nil {
		fmt.Println("Error reading lastname:", err)
		return "", "", "", 0, err
	}

	fmt.Print("Enter your email: ")
	_, err = fmt.Scan(&email)
	if err != nil {
		fmt.Println("Error reading email:", err)
		return "", "", "", 0, err
	}

	fmt.Print("Enter the number of tickets you want to book:")
	_, err = fmt.Scan(&userTickets)
	if err != nil {
		fmt.Println("Error reading user tickets:", err)
		return "", "", "", 0, err
	}
	return firstName, lastName, email, userTickets, err
}

func ValidateUserInput(firstName string, lastName string, email string, userTickets uint8, remainingTickets uint8) (bool, bool, bool) {
	//User input validation
	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(email, "@")
	isValidTickets := userTickets > 0 && userTickets <= remainingTickets

	return isValidName, isValidEmail, isValidTickets
}
