// Command conventions-record checks .bjornstack/conventions.md files
// against the entry format of convention v-conventions-record and fails
// an entry past its review-by date (catalog row c-old-forms-review).
//
// Usage: conventions-record [-today YYYY-MM-DD] [file ...]
// With no file it reads .bjornstack/conventions.md. Exit 0 when clean,
// 1 when anything is reported, 2 on a usage or read error.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record"
)

func main() {
	todayFlag := flag.String("today", time.Now().UTC().Format(time.DateOnly), "the day to check review-by dates against")
	flag.Parse()
	today, err := time.Parse(time.DateOnly, *todayFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "-today: %v\n", err)
		os.Exit(2)
	}
	files := flag.Args()
	if len(files) == 0 {
		files = []string{".bjornstack/conventions.md"}
	}
	status := 0
	for _, path := range files {
		text, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, p := range record.Check(string(text), today) {
			fmt.Printf("%s:%s (c-old-forms-review, strategies/recorded-old-forms.md)\n", path, p)
			status = 1
		}
	}
	os.Exit(status)
}
