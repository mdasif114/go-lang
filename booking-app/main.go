package main

import (
	"fmt"
	"strings"
)

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 3
	var remainingTickets uint8 = 3
	var bookings []string

	greetUsers(conferenceName, conferenceTickets, remainingTickets)

	for {
		firstName, lastName, email, userTickets, err := getUserInput()

		if err != nil {
			continue
		}

		isValidName, isValidEmail, isValidTickets := validateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		if !isValidName {
			print("First name and last name must be at least 2 characters long.\n")
			continue
		}

		if !isValidEmail {
			print("Email address must contain '@' symbol.\n")
			continue
		}

		if !isValidTickets {
			print("Number of tickets must be greater than 0 and less than or equal to remaining tickets.\n")
			continue
		}

		//using if-else statement.
		if userTickets <= remainingTickets {

			bookings, remainingTickets = bookTickets(conferenceName, remainingTickets, userTickets, firstName, lastName, email, bookings)

			firstNames := getFirstNames(bookings)
			fmt.Printf("The first names of booking are: %v \n", firstNames)

			// This block of code will end infinite loop when remaining tickets are 0. It will print a message and break the loop.
			if remainingTickets == 0 {
				fmt.Println("Our conference is booked out. Come back next year.")
				//end the loop
				break
			}
		} else {
			fmt.Println("We have only", remainingTickets, "tickets left. You have exceeded the number of tickets.")
			continue // this will skip the rest of the loop and start a new iteration
		}
	}
}

func greetUsers(conferenceName string, conferenceTickets int, remainingTickets uint8) {
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n",
		conferenceTickets, remainingTickets)
	fmt.Println("Book your tickets here")
}

func getUserInput() (string, string, string, uint8, error) {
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

func getFirstNames(bookings []string) []string {
	firstNames := []string{}
	for _, booking := range bookings {
		var names = strings.Fields(booking) //after splitting the string using Fields, names is an array of strings. The first name is the first element of the array, which can be accessed using names[0].
		firstNames = append(firstNames, names[0])
	}
	return firstNames
}

func validateUserInput(firstName string, lastName string, email string, userTickets uint8, remainingTickets uint8) (bool, bool, bool) {
	//User input validation
	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(email, "@")
	isValidTickets := userTickets > 0 && userTickets <= remainingTickets

	return isValidName, isValidEmail, isValidTickets
}

func bookTickets(conferenceName string, remainingTickets uint8, userTickets uint8, firstName string, lastName string, email string, bookings []string) ([]string, uint8) {
	remainingTickets = remainingTickets - userTickets

	// Using append to add the booking to the slice
	bookings = append(bookings, firstName+" "+lastName)

	fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v \n", firstName, userTickets, email)
	fmt.Printf("Remaining tickets available for conferance %v is: %v `\n", conferenceName, remainingTickets)
	return bookings, remainingTickets
}
