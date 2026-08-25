package web

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type ChequeItem struct {
	Description string
	Amount      int64
}

var (
	datePattern = regexp.MustCompile(`\d{2}/\d{2}/\d{4}`)
	itemNum     = regexp.MustCompile(`^\d+[.,] `)
	amountIn    = regexp.MustCompile(`[-=] ([\d ]+,\d{2})`)
	bareMoney   = regexp.MustCompile(`^[\d ]+,\d{2}$`)
	endMoney = regexp.MustCompile(`([\d ]+,\d{2})\s*$`)
)

func parseAmount(s string) int64 {
	s = strings.ReplaceAll(s, " ", "")
	s = strings.Split(s, ",")[0]
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

func cleanDesc(s string) string {
	s = strings.TrimLeftFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	return s
}

func parseCheque(text string) (string, []ChequeItem, error) {
	var date string
	var items []ChequeItem
	var sum int64
	var total int64
	inTotal := false
	var desc string

	lines := strings.Split(text, "\n")

loop:
	for _, line := range lines {
		if m := datePattern.FindString(line); m != "" && date == "" {
			t, err := time.Parse("02/01/2006", m)
			if err != nil {
				return "", nil, fmt.Errorf("bad date: %w", err)
			}
			date = t.Format("2006-01-02")
		}
		trimmed := strings.TrimSpace(line)

		switch {
		case itemNum.MatchString(trimmed):
			desc = itemNum.ReplaceAllString(trimmed, "")
			desc = cleanDesc(desc)
			desc = strings.TrimSpace(endMoney.ReplaceAllString(desc, ""))
			if m := endMoney.FindStringSubmatch(trimmed); m != nil {
				items = append(items, ChequeItem{
					Description: desc,
					Amount: parseAmount(m[1]),
				})
			}
		case strings.Contains(strings.ToLower(trimmed), "to'lov uchun"):
			inTotal = true
			if m := endMoney.FindStringSubmatch(trimmed); m != nil {
				total = parseAmount(m[1])
				break loop
			}
		case amountIn.MatchString(trimmed) && desc != "":
			items = append(items, ChequeItem{
				Description: desc,
				Amount:      parseAmount(amountIn.FindStringSubmatch(trimmed)[1]),
			})
		case bareMoney.MatchString(trimmed) && desc != "":
			if inTotal {
				total = parseAmount(trimmed)
				break loop
			}
			items = append(items, ChequeItem{
				Description: desc,
				Amount:      parseAmount(trimmed),
			})
		}
	}
	sum = 0
	for _, item := range items {
		sum += item.Amount
	}
	if len(items) == 0 {
		return "", nil, fmt.Errorf("no items found in cheque")
	}
	if sum != total {
		return "", nil, fmt.Errorf("cheque mismatch: items %d != total %d", sum, total)
	}
	return date, items, nil
}
