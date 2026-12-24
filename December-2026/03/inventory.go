package inventory

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrInvalidQty = errors.New("invalid quantity")
	ErrNotEnough = errors.New("not enough stock")
)


type Inventory struct {
	items map[string]int
}

func NewInventory() *Inventory {
	return &Inventory{items: make(map[string]int)}
}

func (inv *Inventory) Add(name string, qty int) error {
	if qty <= 0 {
		return ErrInvalidQty
	}

	_, exist := inv.items[name]

	if exist {
		inv.items[name] += qty
		return nil
	}

	inv.items[name] = qty
	return nil
}

func (inv *Inventory) Remove(name string, qty int) error {
	value, exist := inv.items[name]

	if qty <= 0 {
		return ErrInvalidQty
	}

	if !exist{
		return ErrNotFound
	}

	if value < qty {
		return ErrNotEnough
	}

	if value == qty {
		delete(inv.items, name)
		return nil
	}


	inv.items[name] -= qty

	return nil
}

func (inv *Inventory) Count(name string) int {
	value, exist := inv.items[name]

	if !exist {
		return 0
	}

	return value
}