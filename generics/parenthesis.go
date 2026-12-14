package generics

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Stack — обобщённый стек, параметризованный типом элементов.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	// TODO: извлеките верхний элемент; если стек пуст, верните zero value и false
	var zero T

	if len(s.items) != 0 {
		n := len(s.items)
		el := s.items[n-1]
		s.items = s.items[:n-1]
		return el, true
	}
	return zero, false
}

func (s *Stack[T]) Empty() bool {
	// TODO: верните true, если стек пуст
	return len(s.items) == 0
}

func isBalanced(line string) bool {
	// TODO: используйте Stack[rune], чтобы проверить, что скобки в line сбалансированы:
	// каждая открывающая скобка ( [ { должна закрываться соответствующей закрывающей
	// в правильном порядке; в конце стек должен быть пуст.
	mapping := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	stack := Stack[rune]{make([]rune, 0)}

	for _, s := range line {
		open, ok := mapping[s]
		if !ok {
			stack.Push(s)
			continue
		}

		last, ok := stack.Pop()
		if !ok {
			return false
		}
		if open != last {
			return false
		}
	}

	return len(stack.items) == 0
}

func main_parenthesis() {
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

	var sb strings.Builder
	for i := 1; i <= n; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		if isBalanced(line) {
			sb.WriteString("YES\n")
		} else {
			sb.WriteString("NO\n")
		}
	}
	fmt.Print(sb.String())
}
