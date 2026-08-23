package web

import (
	"expense-tracker/internal/model"
	"expense-tracker/internal/store"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/ledongthuc/pdf"
)

func ListPage(st *store.Store) http.HandlerFunc {
	tmpl, err := template.ParseFiles("web/templates/list.html")
	if err != nil {
		log.Fatal(err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")
		if from == "" {
			from = "0001-01-01"
		}
		if to == "" {
			to = "9999-12-31"
		}
		list, err := st.List(from, to)
		if err != nil {
			fmt.Println("failed to list:", err)
			return
		}
		summary, err := st.Summary(from, to)
		if err != nil {
			fmt.Println("failed to summarize:", err)
		}
		data := struct {
			Expenses []model.Expense
			Summary  model.Summary
		}{Expenses: list, Summary: summary}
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

func DeleteExpense(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.FormValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			fmt.Println("bad id:", err)
			return
		}
		if err := st.Delete(id); err != nil {
			fmt.Println("failed to delete:", err)
			return
		}
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	}
}

func ChequeExpense(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, _, err := r.FormFile("cheque")
		if err != nil {
			fmt.Println("no cheque file: ", err)
			http.Redirect(w, r, "/expenses", http.StatusSeeOther)
			return
		}
		defer file.Close()

		size, _ := file.Seek(0, io.SeekEnd)
		file.Seek(0, io.SeekStart)

		reader, err := pdf.NewReader(file, size)
		if err != nil {
			fmt.Println("failed to read the file: ", err)
			http.Redirect(w, r, "/expenses", http.StatusSeeOther)
			return
		}

		var text string
		for i := 1; i <= reader.NumPage(); i++ {
			page := reader.Page(i)
			if page.V.IsNull() {
				continue
			}
			t, err := page.GetPlainText(nil)
			if err != nil {
				fmt.Println("failed to get text from page: ", err)
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
			text += t
		}

		date, items, err := parseCheque(text)
		if err != nil {
			fmt.Println("faled to parse the cheque: ", err)
			http.Redirect(w, r, "/expenses", http.StatusSeeOther)
			return
		}

		for _, item := range items {
			_, err = st.Add(
				model.Expense{
					Amount:      item.Amount,
					Description: item.Description,
					Date:        date,
					Source:      "cheque",
				},
			)
			if err != nil {
				fmt.Println("failed to add items from cheque: ", err)
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
		}
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	}
}
