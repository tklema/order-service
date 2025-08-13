package cache

import (
	"container/list"
	"fmt"
	"log"
	"order-service-go/internal/model"

	_ "github.com/lib/pq"
)

// кэш представляет собой map (order_uid -> order), двусвязный список для обработки ранних/поздних запросов,
// map (order_uid -> list.Element - ссылка на ключ в списке) и вместимость
type Cache struct {
	cacheField     map[string]model.Order
	listField      *list.List
	mapValueToLink map[string]*list.Element
	capcity        int
}

// создание кэша
func NewCache(capacity int) *Cache {
	return &Cache{cacheField: make(map[string]model.Order), listField: list.New(), mapValueToLink: make(map[string]*list.Element), capcity: capacity}
}

// восстановление кэша из бд
func (cacheVar *Cache) RepairCache(orders map[string]model.Order) {
	// добавление в кэш записей из бд
	if len(cacheVar.cacheField) == 0 {
		cacheVar.cacheField = orders
		for orderUid := range orders {
			cacheVar.mapValueToLink[orderUid] = cacheVar.listField.PushBack(orderUid)
		}
	}

	// вывод логов о восстановке
	log.Printf("cache repaired:\n")
	for k := range cacheVar.cacheField {
		log.Printf("cache order_uid: %s", k)
	}
}

// получение заказа
func (cacheVar *Cache) GetOrderByOrderUid(orderUid string) (model.Order, error) {
	order, ok := cacheVar.cacheField[orderUid]
	if !ok {
		return order, fmt.Errorf("order_uid not found: %s", orderUid)
	}
	cacheVar.listField.MoveToFront(cacheVar.mapValueToLink[orderUid])
	return order, nil
}

// обновление кэша (добавление данных и перезапись в случае заполненном кэше)
func (cacheVar *Cache) UpdateCache(orderUid string, order model.Order) {
	// проверка на заполненность и удаление элемента в ее случае
	if cacheVar.cacheField != nil && len(cacheVar.cacheField) >= cacheVar.capcity {
		listBack := cacheVar.listField.Back()
		if listBack != nil {
			valueListBack := listBack.Value.(string)
			delete(cacheVar.cacheField, valueListBack)
			delete(cacheVar.mapValueToLink, valueListBack)
			cacheVar.listField.Remove(listBack)
		}
	}

	// добавление элемента в кэш
	cacheVar.cacheField[orderUid] = order
	cacheVar.mapValueToLink[orderUid] = cacheVar.listField.PushFront(orderUid)

	// вывод логов обновления кэша
	log.Printf("cache updated:\n")
	for k := range cacheVar.cacheField {
		log.Printf("cache order_uid: %s", k)
	}
}

// получение вместимости
func (cacheVar *Cache) GetCapacity() int {
	return cacheVar.capcity
}
