package types

import (
	"errors"
	"fmt"
	"sync"
)

// Conference holds all the mutable booking state in one place.
// Now it also has a mutex --> it can NOT be copied, because mutex gets copied as well
// It seems like a meaningful practice to keep the locking mechanism and the data together...
type Conference struct {
	mu sync.Mutex
	// embedded structs, no need to write Event.Name, just conf.Name works
	Event
	TicketAccounting
	Bookings []Order
}

// NOTE VP 2026.11.28.: pointer receiver -- Book changes the conference's state, it must be a pointer receiver
// -- otherwise it would be a copy of the Conference and the changes would not be seen by the caller.
// The slice header lives inside the struct, so the append is seen by everyone
// holding this *Conference. No *[]Order needed.
// Receiver: implemented as a "method" on *Conference
// *Conference is the "1st" param, gets modified -- otherwise not, just its copy.
func (conf *Conference) Book(o Order) error {
	conf.mu.Lock()
	defer conf.mu.Unlock()

	if conf.checkOnAmount(o.Amount) {
		conf.Bookings = append(conf.Bookings, o)
		conf.Remaining -= o.Amount
		// NOTE VP 2026.11.28.: just a test, to see if it works
		conf.City = "Berlin"
		conf.Name = "Go Conference 2026"

		// In case everything is fine, return nil -- no error
		return nil
	}

	// NOTE VP 2026.11.28.: return an error if the booking was not successful
	// https://go.dev/doc/tutorial/handle-errors
	return errors.New("Ticket amount issue")
}

// TODO VP 2026.12.05.: change it so it returns errors by default, so it can be thrown upwards
// NOTE VP 2026.11.28.: Caller must hold mu mutex, otherwise it is not thread-safe.
func (conf *Conference) checkOnAmount(amount int) bool {
	if amount < 1 {
		fmt.Printf("Not a valid order\n")
		return false
	}

	if amount > conf.Remaining {
		fmt.Printf("We only have %v tickets remaining\n", conf.Remaining)
		return false
	}

	return true
}
