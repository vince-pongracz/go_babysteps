package main

// format package, needed for Print
import (
	"fmt"
	// dot imports, so that we can use the functions and types from these packages without prefixing them with the package name
	"go_tut/helper"
	. "go_tut/types"
	"go_tut/validators"
	"strconv"
	"strings"
	"sync"
	"time"
)

//  -- and elaborate more about receivers, their types, outline mental model

// NOTE VP 2026.11.27.: Go is pass by value, so pass pointers here
// NOTE VP 2026.11.28.: slices are passed by value too: a {ptr, len, cap} header gets copied.
// Element writes are shared, but append on the copy is NOT seen by the caller.
// Maps behave like references (internally a pointer), slices only partially.
func getting_input(conf *Conference) {

	fmt.Println("Username: ")
	name := helper.LineRead()
	if !validators.IsValidName(name) {
		fmt.Println("give something real -- validateName")
		return
	}

	fmt.Println("Email: ")
	email := helper.LineRead()
	if !validators.IsValidEmail(email) {
		fmt.Println("give something real -- validateEmail")
		return
	}

	if !validators.ValidateAll(name, email) {
		fmt.Println("give something real -- validateAll")
		return
	}

	fmt.Println("Number of tickets: ")
	// NOTE VP 2026.11.27.: Casual struggle with different input types, etc..
	amount, err := strconv.Atoi(helper.LineRead())
	if err != nil {
		fmt.Printf("Atoi issue\n")
		return
	}

	// NOTE VP 2026.11.28.: just a switch case try-out
	city := "London"
	// NOTE VP 2026.11.28.: no need for break, duplicate cases are not allowed...
	switch city {
	case "New York":
		fmt.Println("US")
	// case "New York", "Washington":
	// fmt.Println("US east")
	case "Berlin", "Munich":
		fmt.Println("Germany!")
	case "London":
		fmt.Println("London!")
	default:
		fmt.Println("Default")
	}

	var order Order = Order{
		Name:   name,
		Email:  email,
		Amount: amount,
	}

	// Similar to C, Cpp -- * : get value, & : get address
	// so it's quite similar to C++ ...
	// NOTE VP 2026.11.28.: conf.Remaining works on a pointer too -- Go auto-dereferences
	// struct fields, no need for (*conf). Remaining or conf->Remaining
	issue := conf.Book(order)
	if issue != nil {
		fmt.Printf("Booking issue: %v\n", issue)
		return
	}

	fmt.Printf("User: %v, Tickets: %v\n", order.Name, order.Amount)

	// Increments the wg counter by 1 -- will wait for 1 more goroutine to finish
	// wg.Add(1)
	// start a new thread / goroutine, exits immediately if it finishes...
	// goroutines -- lightweight threads within Go runtime, not OS threads
	// go SendTicket(order)
	// NOTE VP 2026.11.28.: does wg.Add(1), go, and Done in one line.
	wg.Go(func() { SendTicket(order) })

	fmt.Println("---")
	fmt.Printf("Remaining tickets: %v\n", conf.Remaining)

	// Go array
	// NOTE VP 2026.11.27.: array -- fixed size, slice -- dynamic array
	// fixed size array, empty default values
	// var bookings = [50]Order{}
	// Array type, no default values yet
	// var bookings [50]Order
	// bookings[0] = order
	// (the append now happens inside conf.Book above)

	// NOTE VP 2026.11.28.: reject the return, can be done differently -- it is on purpose
	_ = printFirstNames(conf.Bookings)

	fmt.Printf("Booking: %v\n", order)
	// whole array out, let's see
	fmt.Printf("Bookings all: %v\n", conf.Bookings)
	fmt.Printf("Bookings type: %T\n", conf.Bookings)
	fmt.Printf("Bookings length: %v\n", len(conf.Bookings))
	fmt.Println()
}

func printFirstNames(bookings []Order) []string {
	firstNames := []string{}
	// foreach loop
	// Ignore idx using underscore:
	// for idx, item := range *bookings {
	for _, item := range bookings {
		var fname = strings.Fields(item.Name)
		firstNames = append(firstNames, fname[0])
	}

	fmt.Printf("First names: %v\n", firstNames)
	// NOTE VP 2026.11.28.: Go can also return multiple variables/values, similar to python
	return firstNames
}

type GreetingInfo struct {
	confName        string
	allTicketsCount int
}

// NOTE VP 2026.11.28.: for small structs --> pass by value
func printGreeting(info GreetingInfo) {
	fmt.Println("Welcome to the", info.confName)
	fmt.Println("Total tickets available:", info.allTicketsCount)
	fmt.Println("Remaining tickets:", info.allTicketsCount)
	// Default format specifier: %v, which prints the value in a default format
	fmt.Printf("Get your tickets for %v now!\n", info.confName)
	fmt.Println("---")
}

// NOTE VP 2026.11.28.: Like a queue
// if size is 0 --> it is a synchronisation point between producer and consumer
// if size > 0 --> it is like a queue
var ticket_ch chan string = make(chan string, 1)

func SendTicket(order Order) {
	// Signalling that goroutine is/will be done...
	// Decrements the wg counter
	// use defer so may what come it runs at the end of the func..
	// --> Not needed if it is started with wg.Go() -- it does it automatically
	// defer wg.Done()

	// sleep for 10 secs
	time.Sleep(10 * time.Second)

	// Create formatted output
	for i := 0; i < 4; i++ {
		var ticket_msg string = fmt.Sprintf("%v) %v tickets for %v", i, order.Amount, order.Name)
		fmt.Println("\n===")
		fmt.Printf("Sending ticket:\n %v \nto email address %v", ticket_msg, order.Email)
		fmt.Println("\n===")
		ticket_ch <- ticket_msg
		if i%2 == 0 {
			time.Sleep(5 * time.Second)
		}
	}
}

// NOTE VP 2026.11.28.: about locking and mutexes
// https://medium.com/hprog99/mastering-locking-in-go-a-comprehensive-in-depth-guide-db235ccaef45
// defer is interesting

func ReceiveTicket(ch <-chan string, done chan<- struct{}) {
	// https://gobyexample.com/channels
	// Loop exited -> ch was closed and every message was handled.
	// This close runs only, if someone closed the ch...
	// Closing `done` tells main "I'm finished" (any receive on a closed
	// channel returns immediately), so main can exit without cutting us off.
	defer close(done)
	// NOTE VP -- earlier: Why not `defer close(done)`?
	// Here it's equivalent: close is the last statement and
	// there's no other way out of the function.
	// `defer` (placed at the top of the func) is the more idiomatic/robust choice,
	// because it also runs on an early `return` added later, or during a panic --
	// so main can never be left waiting on <-done_ch forever.

	// `for x := range ch` = "keep receiving into x from ch until it's closed AND empty".
	// It's shorthand for:
	//
	//     for {
	//         ticket_msg, ok := <-ch // blocks until a value arrives (or ch is closed)
	//         if !ok {               // ok == false -> ch closed and drained
	//             break
	//         }
	//         ...
	//     }
	//
	// While waiting, this goroutine is parked by the Go scheduler: it uses no CPU,
	// a bit like a FreeRTOS task blocked on xQueueReceive(q, &item, portMAX_DELAY).
	// Differences from a FreeRTOS task:
	//   - goroutines are cheap (KB-sized stacks that grow) and multiplexed onto
	//     a few OS threads by the runtime; no priorities, no fixed stack size.
	//   - if ticket_ch is unbuffered: a send (`ch <- x`) blocks until this loop
	//     receives it -- a rendezvous, more like a queue of length 0 than 1.
	//   - it's not "forever": the loop ends when someone calls close(ch)
	//     (main does that after wg.Wait()). Without that close, this goroutine
	//     would block forever (goroutine leak / deadlock if main waits on it).
	for ticket_msg := range ch {
		fmt.Println("\n////")
		fmt.Println("Received: \n", ticket_msg)
		fmt.Println("////")
	}
}

// wait group -- basic sync functionality
var wg = sync.WaitGroup{}

func main() {
	// Go is statically typed, it infers the type of a variable based on the value assigned to it.
	// Alternative declaration using shorthand syntax (:=), can't declare const-s with that
	conferenceName := "Go Conference"
	const confTickets int = 50

	done_ch := make(chan struct{})
	go ReceiveTicket(ticket_ch, done_ch)

	var conf *Conference = &Conference{
		Name:         conferenceName,
		TotalTickets: confTickets,
		Remaining:    confTickets,
		// slice: Bookings starts as a nil slice, append works on nil just fine
	}
	// Alternative to create a slice with length 0 and initial capacity of 1
	// conf.Bookings = make([]Order, 0, 1)
	// NOTE VP 2026.11.28.: make([]Order, 1) would be length 1 -- one zero-value Orders already in it!

	var g_info GreetingInfo = GreetingInfo{
		allTicketsCount: conf.TotalTickets,
		confName:        conf.Name,
	}

	// NOTE VP 2026.11.28.: maps work like this... -- similar to python maps..
	// var g_info_map = make(map[string]string)
	// g_info_map["confName"] = conferenceName
	// g_info_map["allTicketsCount"] = remainingTickets

	printGreeting(g_info)

	var quit_flag bool = false
	for !quit_flag {
		getting_input(conf)
		quit_flag = conf.Remaining < 1
		if quit_flag {
			fmt.Println("Conference booked out, no more tickets.")
		}
	}

	if quit_flag {
		fmt.Println("This is something plausible")
	} else {
		fmt.Println("This can't happen -- only if concurrency is tested/tried out")
	}

	// Waits until the wait group does not have threads to wait on
	wg.Wait()
	close(ticket_ch)
	// Block until ReceiveTicket closes done_ch (i.e. has printed everything)
	// By default, nothing is sent on this channel
	// Closing the channel also eliminates the reason of blocking on it
	// --> main continues to run
	<-done_ch
}

// TODO VP 2026.12.05.: relocate notes under docs...
// NOTES:
// - Statically typed, it infers the type of a variable based on the value assigned to it.
// -
