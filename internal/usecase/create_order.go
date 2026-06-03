package usecase

import "ordersystem/internal/domain/entity"

type CreateOrderInputDTO struct {
	Price float64 `json:"price"`
	Tax   float64 `json:"tax"`
}

type CreateOrderOutputDTO struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"final_price"`
}

type CreateOrderUseCase struct {
	OrderRepository OrderRepositoryInterface
}

func NewCreateOrderUseCase(repo OrderRepositoryInterface) *CreateOrderUseCase {
	return &CreateOrderUseCase{OrderRepository: repo}
}

func (c *CreateOrderUseCase) Execute(input CreateOrderInputDTO) (CreateOrderOutputDTO, error) {
	order, err := entity.NewOrder(input.Price, input.Tax)
	if err != nil {
		return CreateOrderOutputDTO{}, err
	}
	if err := c.OrderRepository.Save(order); err != nil {
		return CreateOrderOutputDTO{}, err
	}
	return CreateOrderOutputDTO{
		ID:         order.ID,
		Price:      order.Price,
		Tax:        order.Tax,
		FinalPrice: order.FinalPrice,
	}, nil
}
