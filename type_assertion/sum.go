package type_assertion

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// sumNumbers рекурсивно обходит значение v любой вложенности и суммирует
// все числовые значения (float64), пропуская строки, булевы значения и null.
func sumNumbers(v any) float64 {
	// TODO: используйте type assertion (v, ok := x.(T)) для определения
	// типа v: float64 — прибавить к сумме; []any — рекурсивно обойти
	// элементы; map[string]any — рекурсивно обойти значения; иначе — 0.
	var res float64

	switch val := v.(type) {

	case map[string]interface{}:
		for _, child := range val {
			res += sumNumbers(child)
		}

	case []interface{}:
		for _, child := range val {
			res += sumNumbers(child)
		}

	default:
		fl, ok := v.(float64)
		if ok {
			res += fl
		}
	}

	return res
}

func main_sum() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("error reading input")
		return
	}

	var data any
	if err := json.Unmarshal(input, &data); err != nil {
		fmt.Println("invalid input")
		return
	}

	total := sumNumbers(data)
	fmt.Printf("%.2f\n", total)
}
