package types

// C type structs and functions to it separately.
// we can define a struct and its methods in the same package (?)
// Composition -- no inheritance, but we can embed structs into other structs.
// We can also use interfaces to define behavior that can be implemented by different types.
type Order struct {
	Name   string
	Amount int
	Status string
	Email  string
}
