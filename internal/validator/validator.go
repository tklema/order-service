package validator

import (
	"fmt"
	"order-service-go/internal/model"
	"regexp"
	"strings"
)

// общая функция валидации данных заказа
func ValidateOrderData(order model.Order) error {
	if err := validateOrder(order); err != nil {
		return fmt.Errorf("order validation failed: %v", err)
	}

	if err := validateDelivery(order.Delivery); err != nil {
		return fmt.Errorf("delivery validation failed: %v", err)
	}

	if err := validatePayment(order.Payment); err != nil {
		return fmt.Errorf("payment validation failed: %v", err)
	}

	if err := validateItems(order.Items); err != nil {
		return fmt.Errorf("items validation failed: %v", err)
	}

	if order.OrderUid != order.Payment.Transaction {
		return fmt.Errorf("payment.transaction must be equal to order_uid")
	}

	for _, item := range order.Items {
		if order.TrackNumber != item.TrackNumber {
			return fmt.Errorf("item.track_number must be equal to order.track_number")
		}
	}

	return nil
}

// валидация полей заказа
func validateOrder(order model.Order) error {
	if order.OrderUid == "" {
		return fmt.Errorf("order_uid is required")
	}

	if order.TrackNumber == "" {
		return fmt.Errorf("track_number is required")
	}

	if order.DateCreated == "" {
		return fmt.Errorf("date_created is required")
	}

	if order.SmId <= 0 {
		return fmt.Errorf("sm_id must be positive")
	}

	return nil
}

// валидация полей доставки
func validateDelivery(d model.Delivery) error {
	if d.Name == "" {
		return fmt.Errorf("delivery.name is required")
	}

	if d.Email != "" {
		if !strings.Contains(d.Email, "@") {
			return fmt.Errorf("invalid email format")
		}
	} else {
		return fmt.Errorf("email is required")
	}

	if d.Phone != "" {
		if !regexp.MustCompile(`^\+\d{6,15}$`).MatchString(d.Phone) {
			return fmt.Errorf("invalid phone format")
		}
	} else {
		return fmt.Errorf("phone is required")
	}

	if len(d.Zip) < 5 || len(d.Zip) > 10 {
		return fmt.Errorf("zip code must be 5-10 characters")
	}

	return nil
}

// валидация полей оплаты
func validatePayment(p model.Payment) error {
	if p.Transaction == "" {
		return fmt.Errorf("payment.transaction is required")
	}

	if p.Amount < 0 {
		return fmt.Errorf("payment.amount cannot be negative")
	}

	if p.DeliveryCost < 0 {
		return fmt.Errorf("payment.delivery_cost cannot be negative")
	}

	if p.GoodsTotal < 0 {
		return fmt.Errorf("payment.goods_total cannot be negative")
	}

	return nil
}

// валидация полей элементов/вещей заказа
func validateItems(items []model.Item) error {
	if len(items) == 0 {
		return fmt.Errorf("at least one item is required")
	}

	for _, item := range items {
		if item.ChrtId <= 0 {
			return fmt.Errorf("item.chrt_id must be positive")
		}

		if item.NmId <= 0 {
			return fmt.Errorf("item.nm_id must be positive")
		}

		if item.Name == "" {
			return fmt.Errorf("item.name is required")
		}

		if item.Price <= 0 {
			return fmt.Errorf("item.price must be positive")
		}

		if item.TotalPrice <= 0 {
			return fmt.Errorf("item.total_price must be positive")
		}

		if item.Sale < 0 || item.Sale > 100 {
			return fmt.Errorf("item.sale must be between 0 and 100")
		}
	}

	return nil
}
