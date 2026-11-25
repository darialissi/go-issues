package solid

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/darialissi/go-issues/utils"
)

type Discounter interface {
	Discount() float64
}

type DiscountProcessor struct {
	discounter Discounter
}

func NewDiscountProcessor(d Discounter) *DiscountProcessor {
	return &DiscountProcessor{discounter: d}
}

func (p *DiscountProcessor) Process(w io.Writer) {
	s := fmt.Sprintf("%.2f", p.discounter.Discount())
	fmt.Fprintln(w, s)
}

type Percent struct {
	amount float64
}

type Fixed struct {
	amount float64
}

type None struct {
	amount float64
}

func (p *Percent) Discount() float64 {
	return p.amount * 0.9
}

func (f *Fixed) Discount() float64 {
	return f.amount - 100
}

func (n *None) Discount() float64 {
	return n.amount
}

var discountFactories = map[string]func(float64) Discounter{
	"percent": func(a float64) Discounter { return &Percent{amount: a} },
	"fixed":   func(a float64) Discounter { return &Fixed{amount: a} },
	"none":    func(a float64) Discounter { return &None{amount: a} },
}

func applyDiscounts(r io.Reader, w io.Writer) error {
	for line := range utils.ReadLinesChan(r) {

		fields := strings.Fields(line)
		dis, val := fields[0], fields[1]
		amount, _ := strconv.ParseFloat(val, 64)

		factory, ok := discountFactories[dis]
		if !ok {
			continue
		}

		NewDiscountProcessor(factory(amount)).Process(w)
	}

	return nil
}
