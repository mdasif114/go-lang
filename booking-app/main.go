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
	fmt.Scan(&userName)

	fmt.Print("Enter the number of tickets you want to book:")
	fmt.Scan(&userTickets)

	fmt.Printf("User %v booked %v tickets", userName, userTickets)
}
