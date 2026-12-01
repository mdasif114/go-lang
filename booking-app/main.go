package main

import (
	"fmt"
)

func main() {
	conferenceName := "Go Conference"
	const conferenceTickets = 100
	var remainingTickets uint8 = 100

	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n", conferenceTickets, remainingTickets)
	fmt.Println("Book your tickets here")

	//User Inputs
	var userName string
	var firstName string
	var lastName string
	var email string
	var userTickets uint8

	//Declaring an array
	//var bookings [100]string

	//Dynamic list declaration using slice
	var bookings []string

	//alternative way to declare slice
	//bookings := []string{}
	//var bookings = []string{}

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

	//bookings[0] = firstName + " " + lastName

	// Using append to add the booking to the slice
	bookings = append(bookings, firstName+" "+lastName)

	fmt.Printf("The whole array: %v\n", bookings)
	fmt.Printf("The first value of array: %v\n", bookings[0])
	//fmt.Printf("Array type is: %T\n", bookings)
	//fmt.Printf("Array lenght: %v\n", len(bookings))

	fmt.Printf("Slice type is: %T\n", bookings)
	fmt.Printf("Slice lenght: %v\n", len(bookings))

	//fmt.Printf("User %v booked %v tickets", userName, userTickets)
	fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v \n", firstName, userTickets, email)
	fmt.Printf("Remaining tickets available for conferance %v is: %v", conferenceName, remainingTickets)
}
