package kafka

import (
	"encoding/json"
	"log"
	"order-service-go/internal/model"
	"order-service-go/internal/repository"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	readerField     *kafka.Reader
	repositoryField *repository.Repository
}

// создание потребителя
func NewConsumer(brokers []string, topic string, groupId string, repositoryVar *repository.Repository) *Consumer {
	return &Consumer{
		readerField: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupId,
		}),
		repositoryField: repositoryVar,
	}
}

// запуск работы потребителя
func (consumerVar *Consumer) StartConsumer() {
	ctx := consumerVar.repositoryField.GetContext()
	// чтение из кафки, парсинг данных и сохрание в репозитории
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				msg, err := consumerVar.readerField.ReadMessage(ctx)
				if err != nil {
					log.Printf("kafka read error: %v", err)
					continue
				}

				var order model.Order
				if err := json.Unmarshal(msg.Value, &order); err != nil {
					log.Printf("failed to unmarshal order: %v", err)
					continue
				}

				if err := consumerVar.repositoryField.SaveOrder(order); err != nil {
					log.Printf("failed to save order: %v", err)
					continue
				}

				log.Printf("successfully saved order: %s", order.OrderUid)
			}
		}
	}()
}

// закрытие потребителя
func (consumerVar *Consumer) Close() error {
	return consumerVar.readerField.Close()
}
