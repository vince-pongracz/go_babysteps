package types

type Event struct {
	Name string
	City string
}

// Receiver: implemented as a "method" on Event
// it can receive an Event
// No pointer receiver, so it gets a copy of the Event, not the original one
// -- as it does not changes the Event, it is fine
func (e Event) Label() string { return e.Name + " @ " + e.City }

type TicketAccounting struct {
	TotalTickets int
	Remaining    int
}
