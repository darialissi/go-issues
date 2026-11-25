/*
Ввод
4
SET a 10 2
GET a
GET a
GET a

Вывод
10
10
MISS

Необходимо вывести результаты на каждый GET
*/

package cache

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	SET = "SET"
	GET = "GET"
)

// runCache эмулирует cache-aside кэш с TTL в тактах.
// ops — список операций "GET key" и "SET key value ttl".
// Каждая операция — один такт; возвращай результат каждого GET
// (сохранённое значение либо "MISS", если ключа нет или он протух).
func runCache(ops []string) []string {
	results := make([]string, 0, len(ops))

	m := make(map[string]string)
	ttl := make(map[string]int)
	var c int

	for _, line := range ops {
		fields := strings.Fields(line)
		c++

		if fields[0] == SET {
			m[fields[1]] = fields[2]
			t, _ := strconv.Atoi(fields[3])
			ttl[fields[1]] = t + c
		}

		if fields[0] == GET {
			if val, ok := m[fields[1]]; ok {
				if ttl[fields[1]] >= c {
					results = append(results, val)
					continue
				}
			}
			results = append(results, "MISS")
		}
	}
	return results
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	var ops []string
	n := 0
	read := 0
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			n, _ = strconv.Atoi(strings.TrimSpace(line))
			first = false
			continue
		}
		ops = append(ops, line)
		read++
		if read >= n {
			break
		}
	}
	for _, r := range runCache(ops) {
		fmt.Println(r)
	}
}
