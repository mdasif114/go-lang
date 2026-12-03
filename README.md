# Learning Go

A growing set of notes and examples from my day-to-day journey learning Go. The `booking-app/` directory contains the practice application used in these examples.

## Table of Contents

- [Getting Started](#getting-started)
- [Learning Notes](#learning-notes)
  - [Printing and Message Formatting](#printing-and-message-formatting)
  - [Data Types](#data-types)
  - [Variables and Constants](#variables-and-constants)
  - [Reading Console Input](#reading-console-input)
  - [Arrays](#arrays)
  - [Slices](#slices)
  - [Loops](#loops)
  - [Switch Statements](#switch-statements)
  - [Functions](#functions)
  - [Packages and Files](#packages-and-files)
  - [Maps](#maps)
  - [Structs](#structs)
  - [Formatting Ticket Messages](#formatting-ticket-messages)
  - [Simulating Ticket Delivery](#simulating-ticket-delivery)
  - [Concurrency with Goroutines](#concurrency-with-goroutines)

## Getting Started

Run the booking app from its module directory:

```sh
cd booking-app
go run .
```


## Learning Notes

### Printing and Message Formatting

`fmt.Println` prints values separated by spaces and adds a newline:

```go
fmt.Println("Welcome to our", conferenceName, "booking application")
fmt.Println("We have a total of", conferenceTickets, "tickets available.")
fmt.Println("Book your tickets here")
```

`fmt.Printf` formats text using verbs such as `%v` (the value) and `%T` (the value's Go type):

```go
fmt.Printf("Welcome to %v booking application\n", conferenceName)
fmt.Printf("We have a total of %v tickets and %v are still available.\n",
    conferenceTickets, remainingTickets)
fmt.Printf("conferenceTickets has type %T\n", conferenceTickets)
```

### Data Types

Go's integer types have fixed-width variants as well as `int` and `uint`, whose widths depend on the target architecture.

| Type | Description | Range |
| --- | --- | --- |
| `int8` | 8-bit signed integer | -128 to 127 |
| `int16` | 16-bit signed integer | -32,768 to 32,767 |
| `int32` | 32-bit signed integer | -2,147,483,648 to 2,147,483,647 |
| `int64` | 64-bit signed integer | -9,223,372,036,854,775,808 to 9,223,372,036,854,775,807 |
| `uint8` | 8-bit unsigned integer | 0 to 255 |
| `uint16` | 16-bit unsigned integer | 0 to 65,535 |
| `uint32` | 32-bit unsigned integer | 0 to 4,294,967,295 |
| `uint64` | 64-bit unsigned integer | 0 to 18,446,744,073,709,551,615 |

Unsigned integers cannot represent negative values. Choose a type based on the values and operations needed; for general-purpose whole numbers, `int` is commonly used.

Go also provides two floating-point types:

| Type | Description |
| --- | --- |
| `float32` | 32-bit floating-point number |
| `float64` | 64-bit floating-point number; the default type for floating-point literals |

Floating-point values can represent fractional numbers, but their binary representation may introduce rounding differences.

### Variables and Constants

Use `var` to declare a variable with an explicit type, with or without an initial value:

```go
var conferenceName string = "Go Conference"
var conferenceTickets int = 100
var remainingTickets uint8 = 100
```

Inside a function, `:=` declares and initializes a variable while letting Go infer its type:

```go
conferenceName := "Go Conference"
```

The short declaration syntax cannot declare constants. Use `const` instead:

```go
const conferenceTickets = 100
```

### Reading Console Input

`fmt.Scan` reads whitespace-separated input into the variables whose addresses you pass to it:

```go
var userName string
var userTickets uint8

fmt.Print("Enter your username: ")
fmt.Scan(&userName)

fmt.Print("Enter the number of tickets you want to book: ")
fmt.Scan(&userTickets)
```

For robust input handling, check the error returned by `fmt.Scan`.

### Arrays

An array has a fixed length, and all its elements have the same type. Its elements are initialized to their type's zero value:

```go
var bookings [100]string
bookings[0] = "Asif Shaik"
```

You can also initialize an array with values. The length can be inferred from the number of values:

```go
bookings := [3]string{"one", "two", "three"}
```

Unassigned string elements are empty strings, so printing the entire array includes those empty values:

```text
[Asif Shaik                                                                                                   ]
```

### Slices

When the number of elements can change, use a slice. A slice is an indexed, flexible view of an underlying array; its length can grow when values are appended.

Declare an empty slice and add values with `append`:

```go
var bookings []string
bookings = append(bookings, "Asif Shaik")
```

You can also create an empty slice with a literal:

```go
bookings := []string{}
```

### Loops

Go uses the `for` keyword for looping; it does not have separate `while`, `do-while`, or `for-each` loop statements. The `for` loop supports several forms.

Use the traditional form with an initializer, condition, and post statement to iterate by index:

```go
for i := 0; i < len(bookings); i++ {
    fmt.Println(bookings[i])
}
```

Use a condition-only form when you want while-loop behavior:

```go
i := 0
for i < len(bookings) {
    fmt.Println(bookings[i])
    i++
}
```

Use `range` to iterate over a slice or array. It provides both the index and value:

```go
for index, booking := range bookings {
    fmt.Printf("Booking %d: %s\n", index, booking)
}
```

Use `_` to ignore the index when it is not needed. For example, `strings.Fields` splits each booking name into whitespace-separated fields, allowing the first name to be collected:

```go
var firstNames []string
for index, booking := range bookings {
    names := strings.Fields(booking)
    firstNames = append(firstNames, names[0])
    fmt.Printf("The index is %v and the value is %v\n", index, booking)
}
```

If you do not need the index:

```go
for _, booking := range bookings {
    names := strings.Fields(booking)
    firstNames = append(firstNames, names[0])
}
```

`strings.Fields` splits a string into a slice of words using whitespace as the separator. For a booking containing a first and last name, the first name is at index `0`:

```go
names := strings.Fields(booking)
firstName := names[0]
```

You can use this inside a `range` loop to collect first names while also printing each booking's index:

```go
for index, booking := range bookings {
    names := strings.Fields(booking)
    firstNames = append(firstNames, names[0])
    fmt.Printf("The index is %v and the value is %v\n", index, booking)
}
```

If you do not need the index, use `_` to ignore it:

```go
for _, booking := range bookings {
    names := strings.Fields(booking)
    firstNames = append(firstNames, names[0])
}
```
User validation is an important part of the booking application. The following checks are performed on user input:
- The user's first and last name must each be at least 2 characters long.
- The user's email address must contain an "@" symbol.
- The number of tickets requested must be greater than 0 and less than or equal to the number of remaining tickets.

### Switch Statements

Use a `switch` statement to choose a branch based on a value. A `case` can match one or more values, and `default` runs when no case matches:

```go
city := "London"

switch city {
case "New York":
	fmt.Println("Selected city is New York.")
case "London":
	fmt.Println("Selected city is London.")
case "Paris":
	fmt.Println("Selected city is Paris.")
case "Tokyo", "China":
	fmt.Println("Selected city is either Tokyo or China.")
default:
	fmt.Println("The conference location is not available.")
}
```

### Functions

Functions group reusable code and can accept input values, called parameters. In a function declaration, each parameter is followed by its type. This function accepts the conference name, total tickets, and remaining tickets, then prints a greeting without returning a value:

```go
func greetUsers(conferenceName string, conferenceTickets uint8, remainingTickets uint8) {
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n",
		conferenceTickets, remainingTickets)
	fmt.Println("Book your tickets here")
}
```

Call the function with values matching its parameters:

```go
greetUsers(conferenceName, conferenceTickets, remainingTickets)
```

### Packages and Files

The booking app separates its entry point from reusable helpers:

```text
booking-app/
├── go.mod
├── main.go
└── utils/
    └── utils.go
```

Each Go file starts with a package declaration. Files in the same directory and package can use one another's declarations directly. A different package lives in its own directory and is imported using its module path. In this app, `main.go` imports `booking-app/utils` and calls the exported helpers:

```go
utils.GreetUsers(conferenceName, conferenceTickets, remainingTickets)
firstName, lastName, email, userTickets, err := utils.GetUserInput()
isValidName, isValidEmail, isValidTickets :=
    utils.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)
```

Identifiers that begin with an uppercase letter are exported and can be used by other packages; lowercase identifiers are unexported. The `utils` package contains `GreetUsers`, `GetUserInput`, and `ValidateUserInput`.

Run the app from the module directory so Go builds the main package and its imported helper package:

```sh
cd booking-app
go run .
```

### Maps

A map associates unique keys with values. Maps are useful when a value needs to be looked up by a key:

```go
userData := make(map[string]string)
userData["firstName"] = firstName
userData["lastName"] = lastName
userData["email"] = email
```

The map above stores strings, so a numeric ticket count such as `userTickets` would need to be converted before it could be stored in this map. Go's `strconv` package provides conversion functions such as `strconv.FormatUint`.

### Structs

A struct groups related fields, which can have different types. The booking app uses a `UserData` struct to keep each customer's names, email, and ticket count together:

```go
type UserData struct {
    firstName   string
    lastName    string
    email       string
    userTickets uint8
}
```

The app stores bookings in a slice of these structs. `make([]UserData, 0)` creates an initially empty slice, and each validated booking is appended:

```go
var bookings = make([]UserData, 0)

userData := UserData{
    firstName:   firstName,
    lastName:    lastName,
    email:       email,
    userTickets: userTickets,
}
bookings = append(bookings, userData)
```

Fields that start with lowercase letters can be accessed within the `main` package, where `UserData` and the booking logic are defined. Use uppercase field names if other packages need to access them.

Since each booking stores its first name directly, the app can collect first names without splitting a combined name string:

```go
for _, booking := range bookings {
    firstNames = append(firstNames, booking.firstName)
}
```

### Formatting Ticket Messages

`fmt.Printf` formats and writes output directly. `fmt.Sprintf` formats text and returns it as a string, which can be stored or passed elsewhere:

```go
ticketMessage := fmt.Sprintf("%v tickets for %v %v\n", userTickets, firstName, lastName)
fmt.Println(ticketMessage)
```

### Simulating Ticket Delivery

The booking app's `sendTicket` function uses `time.Sleep` to simulate a 10-second delivery delay, then prints the ticket details and destination email. This is only a console simulation, not an actual email send. The function is launched as a goroutine, so the booking loop can continue while delivery is simulated:

```go
wg.Add(1)
go sendTicket(userTickets, firstName, lastName, email)
```

The delivery function formats and prints the ticket:

```go
time.Sleep(10 * time.Second)
ticketMessage := fmt.Sprintf("%v tickets for %v %v\n", userTickets, firstName, lastName)
fmt.Printf("Sending ticket:\n %v \nto email address %v\n", ticketMessage, email)
```

### Concurrency with Goroutines

Calling a function with the `go` keyword starts it in a goroutine, allowing the main booking flow to continue without waiting for the simulated ticket delivery to finish. A goroutine does not keep the program alive after `main` returns, so this app uses a `sync.WaitGroup` to wait for outstanding deliveries.

The wait group counter is incremented before starting each goroutine. `sendTicket` calls `Done` when its work is complete, and `main` calls `Wait` after the booking loop:

```go
var wg sync.WaitGroup

wg.Add(1)
go sendTicket(userTickets, firstName, lastName, email)

// At the end of sendTicket:
wg.Done()

// After the booking loop:
wg.Wait()
```

`Add` increments the counter, `Done` decrements it, and `Wait` blocks until the counter returns to zero. This ensures all ticket-delivery goroutines finish before the program exits.
