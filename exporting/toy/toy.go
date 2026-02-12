// Package toy contains support for managing toy inventory.
package toy

type Toy struct {
	Name string
	Weight int
	onHand int
	sold int
}

// Declare a function named New that accepts values for the
// exported fields. Return a pointer of type Toy that is initialized
// with the parameters.

func New(name string, weight int) *Toy {
	return &Toy{
		Name: name,
		Weight: weight,
	}
}

// Declare a method named OnHand with a pointer receiver that
// returns the current on hand count.

func (toy *Toy) OnHand() int {
	return toy.onHand
}


// Declare a method named UpdateOnHand with a pointer receiver that
// updates and returns the current on hand count.

func (toy *Toy) UpdateOnHand(count int) int {
	toy.onHand += count
	return toy.onHand
}

// Declare a method named Sold with a pointer receiver that
// returns the current sold count.

func (toy *Toy) Sold() int {
	return toy.sold
}

// Declare a method named UpdateSold with a pointer receiver that
// updates and returns the current sold count.

func (toy *Toy) UpdateSold(count int) int {
	toy.sold += count
	return toy.sold
}

// -----------------------------------------------------------------------------