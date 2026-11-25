/*
Ввод

2
acquire a
acquire b
release a
acquire c

Вывод

1
2
1
0

Ввод

1
acquire a
acquire b
release a
acquire c

Вывод

1
WAIT
WAIT
1

Необходимо на каждый ACQUIRE добавить лог номера доступного коннекта или WAIT и в конце вывести макс. длину очереди
*/

package db

import (
	"fmt"
	"strings"
)

const (
	ACQUIRE = "acquire"
	RELEASE = "release"
)

// SimulatePool эмулирует пул из n соединений.
// Для каждого события acquire добавляй в log номер выданного соединения или "WAIT", если клиент встал в очередь.
// release освобождает соединение клиента и отдаёт его первому в очереди.
// maxQueue — максимальная длина очереди ожидания за всю симуляцию.
func SimulatePool(n int, events []string) (log []string, maxQueue int) {
	logs := make([]string, 0)

	busyConns := make(map[string]int)
	waitQueue := make([]string, 0)

	conns := make([]int, n)
	for i := 0; i < n; i++ {
		conns[i] = i + 1
	}

	for _, event := range events {
		fields := strings.Fields(event)
		op, sc := fields[0], fields[1]

		switch op {

		case ACQUIRE:
			if len(conns) == 0 {
				waitQueue = append(waitQueue, sc)
				logs = append(logs, "WAIT")
				maxQueue = max(maxQueue, len(waitQueue))
				continue
			}
			// занимаем [0] коннект
			busyConns[sc] = conns[0]
			logs = append(logs, fmt.Sprintf("%d", conns[0]))
			// удаляем коннект из доступных
			conns = conns[1:]

		case RELEASE:
			conn, ok := busyConns[sc]
			if !ok {
				continue
			}
			delete(busyConns, sc)

			// коннект сразу забирает первый из очереди
			if len(waitQueue) != 0 {
				first := waitQueue[0]
				waitQueue = waitQueue[1:]
				busyConns[first] = conn
			} else {
				// в начало слайса
				conns = append([]int{conn}, conns...)
			}
		}
	}

	return logs, maxQueue
}
