/*
Ввод

user:42 hit
user:42 hit
user:42 miss
session:abc hit
session:abc hit
session:abc hit
product:100 miss
product:100 miss

Вывод

product:100: 0%
session:abc: 100%
user:42: 67%

Необходимо вывести hit_rate на каждый ключ
*/

package cache

import (
	"fmt"
	"sort"
	"strings"
)

const (
	HIT  = "hit"
	MISS = "miss"
)

func processHitMap(m map[string]map[string]int) []string {
	results := make([]string, 0)

	for k := range m {
		succeed, ok := m[k][HIT]
		if !ok {
			succeed = 0
		}
		missed, ok := m[k][MISS]
		if !ok {
			missed = 0
		}

		hit_rate := float64(succeed) / float64(succeed+missed) * 100

		results = append(results, fmt.Sprintf("%s: %.0f%%", k, hit_rate))
	}

	return results
}

func AnalyzeCacheLog(log string) []string {
	m := make(map[string]map[string]int)

	lines := strings.SplitSeq(log, "\n")

	for line := range lines {
		fields := strings.Fields(line)
		key, hit := fields[0], fields[1]

		if m[key] == nil {
			m[key] = make(map[string]int)
		}

		m[key][hit]++
	}

	results := processHitMap(m)

	sort.Strings(results)

	return results
}
