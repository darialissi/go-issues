package embedding

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BaseTop struct {
	Timeout int
	Retries int
}

type Middle struct {
	BaseTop
	Retries int
}

type Top struct {
	Middle
	Region string
}

func main_top() {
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

	lines := make([]string, 0, n)
	for i := 0; i < n; i++ {
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		timeout, _ := strconv.Atoi(fields[0])
		baseRetries, _ := strconv.Atoi(fields[1])
		middleRetries, _ := strconv.Atoi(fields[2])
		region := fields[3]

		top := Top{
			Middle: Middle{
				BaseTop{Timeout: timeout, Retries: baseRetries},
				middleRetries,
			},
			Region: region,
		}

		info := fmt.Sprintf("Timeout=%d Retries=%d BaseRetries=%d Region=%s", top.Timeout, top.Retries, top.Middle.BaseTop.Retries, top.Region)
		lines = append(lines, info)
	}

	if len(lines) > 0 {
		fmt.Println(strings.Join(lines, "\n"))
	}
}
