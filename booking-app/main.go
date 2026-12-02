package main

import (
	"booking-app/utils"
	"fmt"
	"strings"
)

const conferenceTickets = 3

var conferenceName = "Go Conference"
var remainingTickets uint8 = 3
var bookings []string

func main() {

	utils.GreetUsers(conferenceName, conferenceTickets, remainingTickets)

	for {
		firstName, lastName, email, userTickets, err := utils.GetUserInput()

		if err != nil {
			continue
		}

		isValidName, isValidEmail, isValidTickets := utils.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)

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

			remainingTickets = bookTickets(userTickets, firstName, lastName, email)

			firstNames := getFirstNames()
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

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		var names = strings.Fields(booking) //after splitting the string using Fields, names is an array of strings. The first name is the first element of the array, which can be accessed using names[0].
		firstNames = append(firstNames, names[0])
	}
	return firstNames
}

func bookTickets(userTickets uint8, firstName string, lastName string, email string) uint8 {
	remainingTickets = remainingTickets - userTickets

	// Using append to add the booking to the slice
	bookings = append(bookings, firstName+" "+lastName)

	fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v \n", firstName, userTickets, email)
	fmt.Printf("Remaining tickets available for conferance %v is: %v `\n", conferenceName, remainingTickets)
	return remainingTickets
}
