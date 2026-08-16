package web

import (
	"expense-tracker/internal/model"
	"expense-tracker/internal/store"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func ListPage(st *store.Store) http.HandlerFunc {
	tmpl, err := template.ParseFiles("web/templates/list.html")
	if err != nil {
		log.Fatal(err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := st.List("0001-01-01", "9999-12-31")
		if err != nil {
			fmt.Println("failed to list:", err)
			return
		}
		data := struct{ Expenses []model.Expense }{Expenses: list}
		if err := tmpl.Execute(w, data); err != nil {
			fmt.Println("failed to render:", err)
		}
	}
}

func AddExpense(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		description := r.FormValue("description")
		amountStr := r.FormValue("amount")
		date := r.FormValue("date")

		amount, err := strconv.ParseInt(amountStr, 10, 64)
		if err != nil {
			fmt.Println("bad amount:", err)
			return
		}
		_, err = st.Add(
			model.Expense{
				Amount:      amount,
				Description: description,
				Date:        date,
				Source:      "manual",
			},
		)
		if err != nil {
			fmt.Println("failed to add:", err)
			return
		}
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	}
}
