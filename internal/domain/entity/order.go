package entity

import (
	"errors"

	"github.com/google/uuid"
)

type Order struct {
	ID         string
	Price      float64
	Tax        float64
	FinalPrice float64
}

func NewOrder(price, tax float64) (*Order, error) {
	o := &Order{
		ID:    uuid.NewString(),
		Price: price,
		Tax:   tax,
	}
	if err := o.validate(); err != nil {
		return nil, err
	}
	o.FinalPrice = o.Price + o.Tax
	return o, nil
}

func (o *Order) validate() error {
	if o.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	if o.Tax < 0 {
		return errors.New("tax must be non-negative")
	}
	return nil
}
