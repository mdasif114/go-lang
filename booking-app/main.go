package main

import (
	"booking-app/utils"
	"fmt"
	"sync"
	"time"
)

const conferenceTickets = 3

var conferenceName = "Go Conference"
var remainingTickets uint8 = 3
var bookings = make([]UserData, 0)

type UserData struct {
	firstName   string
	lastName    string
	email       string
	userTickets uint8
}

var wg sync.WaitGroup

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

			bookTickets(userTickets, firstName, lastName, email)

			wg.Add(1) // this will increment the counter of the waitgroup by 1
			go sendTicket(userTickets, firstName, lastName, email)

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
	wg.Wait() // this will wait for all the goroutines to finish before exiting the program
}

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		firstNames = append(firstNames, booking.firstName)
	}
	return firstNames
}

func bookTickets(userTickets uint8, firstName string, lastName string, email string) {
	remainingTickets = remainingTickets - userTickets

	// Create a map to store user data
	/*var userData = make(map[string]string) // make is use to create an empty map.
	userData["firstName"] = firstName
	userData["lastName"] = lastName
	userData["email"] = email
	userData["userTickets"] = strconv.FormatUint(uint64(userTickets), 10)*/

	// Create a struct to store user data instead
	var userData = UserData{
		firstName:   firstName,
		lastName:    lastName,
		email:       email,
		userTickets: userTickets,
	}
	// Using append to add the booking to the slice
	bookings = append(bookings, userData)
	fmt.Printf("List of bookings is: %v \n", bookings)

	fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v \n", firstName, userTickets, email)
	fmt.Printf("Remaining tickets available for conferance %v is: %v `\n", conferenceName, remainingTickets)
}

func sendTicket(userTickets uint8, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second) // this will hold the execution of the program for 10 seconds to simulate sending an email
	var ticketMessage = fmt.Sprintf("%v tickets for %v %v \n", userTickets, firstName, lastName)
	fmt.Println("================================")
	fmt.Printf("Sending ticket:\n %v \nto email address %v\n", ticketMessage, email)
	fmt.Println("================================")
	wg.Done() // this will decrement the counter of the waitgroup by 1
}
