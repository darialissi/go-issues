package solid

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/darialissi/go-issues/utils"
)

// feeStrategy — контракт стратегии комиссии (OCP): новый способ оплаты
// добавляется отдельной реализацией интерфейса, роутер менять не нужно.
type feeStrategy interface {
	fee(amount float64) float64
}

type cardFee struct{}

func (cardFee) fee(amount float64) float64 { return amount * 0.02 }

type wireFee struct{}

func (wireFee) fee(amount float64) float64 { return amount * 0.005 }

type cryptoFee struct{}

func (cryptoFee) fee(amount float64) float64 { return amount * 0.01 }

var strategyFactory = map[string]feeStrategy{
	"card":   cardFee{},
	"wire":   wireFee{},
	"crypto": cryptoFee{},
}

// processPayments читает строки `type amount`, применяет по типу нужную
// стратегию комиссии и печатает `type: fee=X.XX`. Роутер (таблица стратегий)
// закрыт для модификации — новый тип регистрируется отдельной стратегией.
func processPayments(r io.Reader, w io.Writer) error {

	for line := range utils.ReadLinesChan(r) {
		tp, am, _ := strings.Cut(line, " ")

		factory, ok := strategyFactory[tp]

		if !ok {
			continue
		}

		amount, _ := strconv.ParseFloat(am, 64)
		fee := factory.fee(amount)

		log := fmt.Sprintf("%s: fee=%.2f", tp, fee)
		fmt.Fprintln(w, log)
	}
	return nil
}
