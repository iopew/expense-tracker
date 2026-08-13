package main

import (
	"expense-tracker/internal/model"
	"expense-tracker/internal/store"
	"fmt"
)

func main() {
	st, err := store.Open("prove.db")
	if err != nil {
		fmt.Println("Open failed: ", err)
		return
	}
	fmt.Println("File has been opened successfully!")

	id1, err := st.Add(
		model.Expense{
			Amount:      10000,
			Description: "bread",
			Date:        "2026-08-12",
			Source:      "manual",
		},
	)
	if err != nil {
		fmt.Println("failed to add")
		return
	}
	fmt.Println("added id: ", id1)

	id2, err := st.Add(
		model.Expense{
			Amount:      20000,
			Description: "eggs",
			Date:        "2026-08-12",
			Source:      "manual",
		},
	)
	if err != nil {
		fmt.Println("failed to add")
		return
	}
	fmt.Println("added id: ", id2)

	id3, err := st.Add(
		model.Expense{
			Amount:      150000,
			Description: "chicken",
			Date:        "2026-08-11",
			Source:      "manual",
		},
	)
	if err != nil {
		fmt.Println("faied to add")
		return
	}
	fmt.Println("added id: ", id3)

	list, err := st.List("2026-08-11", "2026-08-12")
	if err != nil {
		fmt.Println("failed to get the list: ", err)
		return
	}
	for _, e := range list {
		fmt.Printf("%v\n", e)
	}

	summary, err := st.Summary("2026-08-11", "2026-08-12")
	if err != nil {
		fmt.Println("failed to summarize: ", err)
	}
	fmt.Println(summary)
}
