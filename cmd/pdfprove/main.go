package main

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

func parseAmount(s string) int64 {
	s = strings.ReplaceAll(s, " ", "")
	s = strings.Split(s, ",")[0]
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		log.Fatal("amount parsing failed:", err)
	}
	return n
}

func main() {
	file, reader, err := pdf.Open("testdata/cheque-sample.pdf")
	if err != nil {
		log.Fatal("open:", err)
	}
	defer file.Close()

	var text string

	for i := 1; i <= reader.NumPage(); i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		t, err := page.GetPlainText(nil)
		if err != nil {
			log.Fatal("page", i, ":", err)
		}
		text += t
	}
	datePattern := regexp.MustCompile(`\d{2}/\d{2}/\d{4}`)
	itemNum := regexp.MustCompile(`^\d+\. `)
	amountIn := regexp.MustCompile(`= ([\d ]+,\d{2})`)
	bareMoney := regexp.MustCompile(`^[\d ]+,\d{2}$`)
	lines := strings.Split(text, "\n")
	var desc string
	var sum int64
	var total int64
	inTotal := false
loop:
	for _, line := range lines {
		if m := datePattern.FindString(line); m != "" {
			t, err := time.Parse("02/01/2006", m)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println("date:", t.Format("2006-01-02"))
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case itemNum.MatchString(trimmed):
			desc = itemNum.ReplaceAllString(trimmed, "")
		case strings.Contains(trimmed, "TO'LOV UCHUN"):
			inTotal = true
		case amountIn.MatchString(trimmed) && desc != "":
			amount := parseAmount(amountIn.FindStringSubmatch(trimmed)[1])
			sum += amount
			fmt.Println(desc, "|", amount)
		case bareMoney.MatchString(trimmed) && desc != "":
			if inTotal {
				total = parseAmount(trimmed)
				break loop
			}
			amount := parseAmount(trimmed)
			sum += amount
			fmt.Println(desc, "|", amount)
		}
	}
	if sum == total {
		fmt.Println("total:", total, "sum == total: OK")
	} else {
		fmt.Println("MISMATCH", sum, "!=", total)
	}
}
