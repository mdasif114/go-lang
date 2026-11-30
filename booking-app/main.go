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
	var userTickets uint8

	fmt.Print("Enter your username: ")
	_, err := fmt.Scan(&userName)
	if err != nil {
		fmt.Println("Error reading username:", err)
		return
	}

	fmt.Print("Enter the number of tickets you want to book:")
	_, err = fmt.Scan(&userTickets)
	if err != nil {
		fmt.Println("Error reading user tickets:", err)
		return
	}

	fmt.Printf("User %v booked %v tickets", userName, userTickets)
}
