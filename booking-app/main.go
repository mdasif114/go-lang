package main

import (
	"fmt"
	"strings"
)

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 100
	var remainingTickets uint8 = 100
	var bookings []string

	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n", conferenceTickets, remainingTickets)
	fmt.Println("Book your tickets here")

	for {
		var userName string
		var firstName string
		var lastName string
		var email string
		var userTickets uint8

		fmt.Print("Enter your username: ")
		_, err := fmt.Scan(&userName)
		if err != nil {
			fmt.Println("Error reading username:", err)
			return
		}

		fmt.Print("Enter your firstname: ")
		_, err = fmt.Scan(&firstName)
		if err != nil {
			fmt.Println("Error reading firstname:", err)
			return
		}

		fmt.Print("Enter your lastname: ")
		_, err = fmt.Scan(&lastName)
		if err != nil {
			fmt.Println("Error reading lastname:", err)
			return
		}

		fmt.Print("Enter your email: ")
		_, err = fmt.Scan(&email)
		if err != nil {
			fmt.Println("Error reading email:", err)
			return
		}

		fmt.Print("Enter the number of tickets you want to book:")
		_, err = fmt.Scan(&userTickets)
		if err != nil {
			fmt.Println("Error reading user tickets:", err)
			return
		}

		remainingTickets = remainingTickets - userTickets

		// Using append to add the booking to the slice
		bookings = append(bookings, firstName+" "+lastName)

		fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v \n", firstName, userTickets, email)
		fmt.Printf("Remaining tickets available for conferance %v is: %v", conferenceName, remainingTickets)

		firstNames := []string{}
		for _, booking := range bookings {
			var names = strings.Fields(booking) //after splitting the string using Fields, names is an array of strings. The first name is the first element of the array, which can be accessed using names[0].
			firstNames = append(firstNames, names[0])
		}

		fmt.Printf("The first names of booking are: %v \n", firstNames)

	}
}
