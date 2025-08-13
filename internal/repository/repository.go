package repository

import (
	"context"
	"order-service-go/internal/cache"
	"order-service-go/internal/database"
	"order-service-go/internal/model"
	"order-service-go/internal/validator"

	_ "github.com/lib/pq"
)

// репозиторий хранит в себе бд и кэш
type Repository struct {
	databaseField *database.Database
	cacheField    *cache.Cache
	contextField  context.Context
}

// создание репозитория
func NewRepository(db *database.Database, cache *cache.Cache, context context.Context) *Repository {
	return &Repository{databaseField: db, cacheField: cache, contextField: context}
}

// восстановление кэша
func (repositoryVar *Repository) RepairCache() error {
	orders, err := repositoryVar.databaseField.GetNOrders(repositoryVar.contextField, repositoryVar.cacheField.GetCapacity())
	if err != nil {
		return err
	}

	repositoryVar.cacheField.RepairCache(orders)
	return nil
}

// получение информации о заказе
func (repositoryVar *Repository) GetOrderByOrderUid(orderUid string) (model.Order, error) {
	// получение заказа из кэша
	order, err := repositoryVar.cacheField.GetOrderByOrderUid(orderUid)
	if err == nil {
		return order, nil
	}

	// получение заказа из бд (в случае отстутсвия в бд)
	order, err = repositoryVar.databaseField.GetOrderByOrderUid(repositoryVar.contextField, orderUid)
	if err != nil {
		return order, err
	}

	// сохранение заказа в кэше, если он есть в бд, но нет в кэше
	repositoryVar.cacheField.UpdateCache(orderUid, order)
	return order, nil
}

// сохранение заказа
func (repositoryVar *Repository) SaveOrder(order model.Order) error {
	// валидация заказа
	if err := validator.ValidateOrderData(order); err != nil {
		return err
	}
	return repositoryVar.databaseField.SaveOrder(repositoryVar.contextField, order)
}

// получение контекста
func (repositoryVar *Repository) GetContext() context.Context {
	return repositoryVar.contextField
}

// закрытие репозитория
func (repositoryVar *Repository) Close() error {
	return repositoryVar.databaseField.Close()
}
