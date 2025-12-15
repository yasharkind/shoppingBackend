package service

import (
	"log"
	"main/base/appconfig"
	"main/dao"
	"main/entity"
)

type OrderService interface {
	Save(entity.Order) entity.Order
	FindAllByUser(id int) []*entity.Order
}

type orderService struct {
	orderdao dao.OrderDao
}

func (service *orderService) Save(order entity.Order) entity.Order {
	id, err := service.orderdao.Create(order)
	if err != nil {
		log.Panic(err.Error())
	}
	order.Id = id
	return order
}

func (service *orderService) FindAllByUser(id int) []*entity.Order {
	orders,_,_ := service.orderdao.ListByUser(id, 0,1000)
	return orders
}


func NewOrder(config *appconfig.Config) OrderService {
	return &orderService{orderdao : dao.NewOrderDao(config)}
}
