package utils

import (
	"bufio"
	"io"
	"sort"
)

// yield аналог для построчного чтения
func ReadLinesChan(r io.Reader) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch) // Важно: закрываем канал, когда горутина завершится
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			ch <- scanner.Text()
		}
		// Ошибку scanner.Err() здесь можно передать через отдельный канал,
		// если это необходимо.
	}()
	return ch
}

func SortMap[V any](m map[string]V) map[string]V {
	res := make(map[string]V, len(m))

	// 1. Извлекаем ключи
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// 2. Сортируем лексикографически
	sort.Strings(keys)

	// 3. Пишем мапу
	for _, k := range keys {
		res[k] = m[k]
	}

	return res
}
