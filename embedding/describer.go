package embedding

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Base struct {
	name string
}

func (b Base) Describe() string {
	return b.name + ": generic component"
}

type Sensor struct {
	Base
	readingType string
}

// Sensor не переопределяет Describe — используется продвинутый метод Base.

type Actuator struct {
	Base
	power int
}

func (a Actuator) Describe() string {
	// TODO: переопределите метод так, чтобы результат был
	//   "<результат a.Base.Describe()> -> actuator with power <power>"
	// Вызывайте базовую реализацию явно через a.Base.Describe(),
	// иначе получится бесконечная рекурсия.
	s := fmt.Sprintf("%s -> actuator with power %d", a.Base.Describe(), a.power)
	return s
}

type Controller struct {
	Base
	children int
}

func (c Controller) Describe() string {
	// TODO: переопределите метод так, чтобы результат был
	//   "[controller] <результат c.Base.Describe()> managing <children> children"
	// Вызывайте базовую реализацию явно через c.Base.Describe().
	s := fmt.Sprintf("%s managing %d children", c.Base.Describe(), c.children)
	return s
}

type Describer interface {
	Describe() string
}

func main_describer() {
	reader := bufio.NewReader(os.Stdin)
	firstLine, err := reader.ReadString('\n')
	firstLine = strings.TrimSpace(firstLine)
	if firstLine == "" && err != nil {
		return
	}
	n, convErr := strconv.Atoi(firstLine)
	if convErr != nil {
		return
	}

	items := make([]Describer, 0, n)
	for i := 0; i < n; i++ {
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		kind := fields[0]
		name := fields[1]
		extra := fields[2]

		switch kind {
		case "sensor":
			s := Sensor{
				Base{name: name},
				extra,
			}
			items = append(items, s)

		case "actuator":
			ext, _ := strconv.Atoi(extra)
			a := Actuator{
				Base{name: name},
				ext,
			}
			items = append(items, a)

		case "controller":
			ext, _ := strconv.Atoi(extra)
			c := Controller{
				Base{name: name},
				ext,
			}
			items = append(items, c)
		}
	}

	lines := make([]string, 0, len(items))
	for _, it := range items {
		lines = append(lines, it.Describe())
	}

	if len(lines) > 0 {
		fmt.Println(strings.Join(lines, "\n"))
	}
}
