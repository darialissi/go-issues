package solid

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/darialissi/go-issues/utils"
)

type currency string

type amount float64

const (
	RUB currency = "RUB"
	USD currency = "USD"
	EUR currency = "EUR"
)

func (c currency) Valid() bool {
	switch c {
	case RUB, USD, EUR:
		return true
	}
	return false
}

func (a amount) Valid() bool {
	if a > 0 {
		return true
	}
	return false
}

type Input struct {
	Amount   amount   `json:"amount"`
	Currency currency `json:"currency"`
}

func validatePayment(r io.Reader, w io.Writer) error {
	// Прочитай JSON-объекты построчно.
	// Для каждого напечатай "ok", если amount > 0 и currency в {USD, EUR, RUB},
	// иначе "invalid". Неразбираемую строку считай "invalid", пустую — пропусти.
	// Никаких побочных эффектов: только чтение из r и запись в w.
	var input Input

	for line := range utils.ReadLinesChan(r) {
		if err := json.Unmarshal([]byte(line), &input); err != nil {
			fmt.Fprintln(w, "invalid")
			continue
		}

		if !input.Currency.Valid() {
			fmt.Fprintln(w, "invalid")
			continue
		}

		if !input.Amount.Valid() {
			fmt.Fprintln(w, "invalid")
			continue
		}

		fmt.Println("ok")
	}

	return nil
}
