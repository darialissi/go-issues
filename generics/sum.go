package generics

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Number — обобщённое ограничение для суммируемых числовых типов.
type Number interface {
	~int | ~int64 | ~int32 | ~float64 | ~float32
}

// Record — одна запись о продаже.
type Record struct {
	Name   string
	Amount int64
}

// SumBy группирует items по ключу, извлечённому keyFn, и суммирует значения valFn.
func SumBy[T any, K comparable, V Number](items []T, keyFn func(T) K, valFn func(T) V) map[K]V {
	// TODO: постройте map[K]V, где для каждого элемента items ключ — keyFn(item),
	// а значение — сумма valFn(item) по всем элементам с этим ключом
	m := make(map[K]V)

	for _, item := range items {
		m[keyFn(item)] += valFn(item)
	}
	return m
}

func main_sum() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if len(lines) == 0 {
		return
	}

	n, _ := strconv.Atoi(strings.TrimSpace(lines[0]))

	records := make([]Record, 0, n)
	for i := 1; i <= n && i < len(lines); i++ {
		parts := strings.Fields(lines[i])
		if len(parts) < 2 {
			continue
		}
		amount, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			continue
		}
		records = append(records, Record{Name: parts[0], Amount: amount})
	}

	sums := SumBy(records,
		func(r Record) string { return r.Name },
		func(r Record) int64 { return r.Amount },
	)

	keys := make([]string, 0, len(sums))
	for k := range sums {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&sb, "%s %d\n", k, sums[k])
	}
	fmt.Print(sb.String())
}
