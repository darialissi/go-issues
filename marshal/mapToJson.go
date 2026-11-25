package marshal

import (
	"encoding/json"

	"github.com/darialissi/go-issues/utils"
)

func ToJSON(pairs map[string]string) (string, error) {
	sorted := utils.SortMap(pairs)

	data, err := json.Marshal(sorted)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
