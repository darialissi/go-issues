/*
Ввод

2
PUT a 1
PUT b 2
GET a
PUT c 3
GET b
GET a
GET c

Вывод

1
MISS
1
3

Вы пишете слой read-through кэша для сервиса профилей.
Горячие ключи должны оставаться в памяти, а редко используемые — вытесняться, чтобы кэш не разрастался.
Классическое решение — политика LRU (least-recently-used): когда места нет, выкидываем тот элемент, к которому дольше всего не обращались.
*/

package cache

import (
	"container/list"
	"strings"
)

type entry struct{ key, val string }

var ll = list.New()
var idx = map[string]*list.Element{}

// runLRU обрабатывает поток команд PUT/GET через LRU-кэш ёмкости capacity
// и возвращает результат каждого GET по порядку (значение или "MISS").
func RunLRU(capacity int, commands []string) []string {
	res := make([]string, 0)

	for _, line := range commands {

		fields := strings.Fields(line)
		com, key := fields[0], fields[1]

		var v string
		if el, ok := idx[key]; ok {
			ll.MoveToFront(el)
			v = el.Value.(*entry).val
		}

		switch com {
		// обращение к ключу — двигаем в голову
		case "GET":
			if v != "" {
				res = append(res, v)
			} else {
				res = append(res, "MISS")
			}

		case "PUT":
			val := fields[2]
			// вставка нового
			el := ll.PushFront(&entry{key, val})
			idx[key] = el

			// вытеснение при переполнении: len(idx) > C
			if len(idx) > capacity {
				old := ll.Back() // самый старый
				ll.Remove(old)
				delete(idx, old.Value.(*entry).key)
			}
		}
	}

	return res
}

// func main() {
// 	scanner := bufio.NewScanner(os.Stdin)
// 	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
// 	var lines []string
// 	for scanner.Scan() {
// 		lines = append(lines, scanner.Text())
// 	}
// 	if len(lines) == 0 {
// 		return
// 	}
// 	var capacity int
// 	fmt.Sscanf(strings.TrimSpace(lines[0]), "%d", &capacity)
// 	for _, r := range runLRU(capacity, lines[1:]) {
// 		fmt.Println(r)
// 	}
// }
