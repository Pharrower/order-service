// lintdemo.go — демонстрация ошибки, которую ловит golangci-lint (errcheck).
package main

import "errors"

// SaveOrder сохраняет заказ и возвращает ошибку.
func SaveOrder(id string) error {
	if id == "" {
		return errors.New("empty order id")
	}
	return nil
}

// ProcessOrder вызывает SaveOrder и намеренно игнорирует ошибку.
func ProcessOrder() {
	SaveOrder("42") // errcheck: return value of SaveOrder is not checked
}
