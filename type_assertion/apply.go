/*
Ввод

3
set b 2
set a 1
set c 3

Вывод

a=1
b=2
c=3
warnings: 0
*/

package type_assertion

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Cmd interface {
	Apply(store map[string]int)
}

type SetCmd struct {
	Key   string
	Value int
}

func (s SetCmd) Apply(store map[string]int) {
	store[s.Key] = s.Value
}

type IncrCmd struct {
	Key   string
	Delta int
}

func (i IncrCmd) Apply(store map[string]int) {
	store[i.Key] += i.Delta
}

type DelCmd struct {
	Key string
}

func (d DelCmd) Apply(store map[string]int) {
	delete(store, d.Key)
}

type BatchCmd struct {
	Cmds []any
}

type UnknownCmd struct {
	Raw string
}

func parseSimple(line string) any {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return UnknownCmd{Raw: line}
	}
	switch fields[0] {
	case "set":
		if len(fields) >= 3 {
			if v, err := strconv.Atoi(fields[2]); err == nil {
				return SetCmd{Key: fields[1], Value: v}
			}
		}
	case "incr":
		if len(fields) >= 3 {
			if v, err := strconv.Atoi(fields[2]); err == nil {
				return IncrCmd{Key: fields[1], Delta: v}
			}
		}
	case "del":
		if len(fields) >= 2 {
			return DelCmd{Key: fields[1]}
		}
	}
	return UnknownCmd{Raw: line}
}

// TODO: реализуйте apply — через type switch определите конкретный тип cmd
// и примените его к store: BatchCmd обработайте рекурсивно (вызовите apply
// для каждой вложенной команды), SetCmd/IncrCmd/DelCmd — по своим правилам,
// а для неизвестного типа увеличьте *warnings и не прерывайте обработку.
func apply(store map[string]int, warnings *int, cmd any) {
	switch obj := cmd.(type) {
	case Cmd:
		obj.Apply(store)
	case BatchCmd:
		for _, el := range obj.Cmds {
			apply(store, warnings, el)
		}
	default:
		(*warnings)++
	}
}

func main_apply() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	n := 0
	if scanner.Scan() {
		if v, err := strconv.Atoi(strings.TrimSpace(scanner.Text())); err == nil {
			n = v
		}
	}

	entries := make([]any, 0, n)
	for i := 0; i < n; i++ {
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "batch" {
			m := 0
			if len(fields) >= 2 {
				if v, err := strconv.Atoi(fields[1]); err == nil {
					m = v
				}
			}
			subs := make([]any, 0, m)
			for j := 0; j < m; j++ {
				if !scanner.Scan() {
					break
				}
				subs = append(subs, parseSimple(scanner.Text()))
			}
			entries = append(entries, BatchCmd{Cmds: subs})
		} else {
			entries = append(entries, parseSimple(line))
		}
	}

	store := make(map[string]int)
	warnings := 0
	// TODO: примените все entries к store с помощью apply.
	for _, entry := range entries {
		apply(store, &warnings, entry)
	}

	keys := make([]string, 0, len(store))
	for k := range store {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s=%d\n", k, store[k])
	}
	fmt.Printf("warnings: %d\n", warnings)
}
