package web

import (
	"expense-tracker/internal/model"
	"expense-tracker/internal/store"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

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
		file.Seek(0, io.SeekStart)
		buf := make([]byte, 512)
		n, err := file.Read(buf)
		if err != nil && err != io.EOF {
			fmt.Println("failed to buffer: ", err)
			http.Redirect(w, r, "/expenses", http.StatusSeeOther)
			return
		}
		contentType := http.DetectContentType(buf[:n])
		isPDF := contentType == "application/pdf"
		fmt.Println("peek: ", contentType, "isPDF: ", isPDF)

		var text string
		usedOCR := false
		if isPDF { // family A: PDFs
			size, _ := file.Seek(0, io.SeekEnd)
			file.Seek(0, io.SeekStart)

			reader, err := pdf.NewReader(file, size)
			if err != nil {
				fmt.Println("failed to read the file: ", err)
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}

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
			if strings.TrimSpace(text) == "" {
				//Family B: JPEG scanned into PDF
				tmpPdf, err := os.CreateTemp("", "cheque-*.pdf")
				if err != nil {
					fmt.Println("failed to create tempPDF: ", err)
					http.Redirect(w, r, "/expenses", http.StatusSeeOther)
					return
				}
				defer os.Remove(tmpPdf.Name())
				defer tmpPdf.Close()

				file.Seek(0, io.SeekStart)
				io.Copy(tmpPdf, file)
				tmpPdf.Close()
				tmpPng, err := os.CreateTemp("", "cheque-*.png")
				if err != nil {
					fmt.Println("failed to create tempPNG: ", err)
					http.Redirect(w, r, "/expenses", http.StatusSeeOther)
					return
				}
				defer os.Remove(tmpPng.Name())
				defer tmpPng.Close()
				tmpPng.Close()
				
				sipsCmd := exec.Command("sips", "-s", "format", "png", "--resampleWidth","1200", tmpPdf.Name(), "--out", tmpPng.Name())
				if err := sipsCmd.Run(); err != nil {
					fmt.Println("sips failed: ", err)
					http.Redirect(w, r, "/expenses", http.StatusSeeOther)
					return
				}
				if aiDate, aiItems, aiErr := geminiExtract(tmpPng.Name()); aiErr == nil {
				fmt.Println("gemini scanned-pdf: date", aiDate, "items: ", len(aiItems))
				if aiDate == "" {
					aiDate = time.Now().Format("2006-01-02")
					fmt.Println("gemini no date, using today:", aiDate)
				} else if aiDate < "2025-01-01" || aiDate > "2027-12-31" {
					fmt.Println("gemini date out of range", aiDate, "using today")
					aiDate = time.Now().Format("2006-01-02")
				}
				for _, item := range aiItems {
					if _, err := st.Add(
						model.Expense{
							Amount: item.Amount,
							Description: item.Description,
							Date: aiDate,
							Source: "cheque",
						},
					); err != nil {
						fmt.Println("failed to add items from cheque: ", err)
						http.Redirect(w, r, "/expenses", http.StatusSeeOther)
						return 
					}
				}
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
				cmd := exec.Command("tesseract", tmpPng.Name(), "stdout", "-l", "eng")
				out, err := cmd.Output()
				if err != nil {
					fmt.Println("tesseract failed: ", err)
					http.Redirect(w, r, "/expenses", http.StatusSeeOther)
					return
				}
				text += string(out)
				usedOCR = true
			}
		} else {
			tmp, err := os.CreateTemp("", "cheque-*.png")
			if err != nil {
				fmt.Println("failed to create temp: ", err)
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
			defer os.Remove(tmp.Name())
			defer tmp.Close()

			file.Seek(0, io.SeekStart)
			io.Copy(tmp, file)
			tmp.Close()
			sipsCmd2 := exec.Command("sips", "-s", "format", "png", "--resampleWidth", "1200", tmp.Name(), "--out", tmp.Name())
			if err := sipsCmd2.Run(); err != nil {
				fmt.Println("sips resample failed:", err)
			}
			if aiDate, aiItems, aiErr := geminiExtract(tmp.Name()); aiErr == nil {
				fmt.Println("gemini image: date", aiDate, "items: ", len(aiItems))
				if aiDate == "" {
					aiDate = time.Now().Format("2006-01-02")
					fmt.Println("gemini no date, using today:", aiDate)
				} else if aiDate < "2025-01-01" || aiDate > "2027-12-31" {
					fmt.Println("gemini date out of range", aiDate, "using today")
					aiDate = time.Now().Format("2006-01-02")
				}
				for _, item := range aiItems {
					if _, err := st.Add(
						model.Expense{
							Amount: item.Amount,
							Description: item.Description,
							Date: aiDate,
							Source: "cheque",
						},
					); err != nil {
						fmt.Println("failed to add items from cheque: ", err)
						http.Redirect(w, r, "/expenses", http.StatusSeeOther)
						return 
					}
				}
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
			cmd := exec.Command("tesseract", tmp.Name(), "stdout", "-l", "eng")
			out, err := cmd.Output()
			if err != nil {
				fmt.Println("tesseract failed: ", err)
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
			text += string(out)
			usedOCR = true
		}

		date, items, err := parseCheque(text)
		if err != nil {
			fmt.Println("faled to parse the cheque: ", err)
			http.Redirect(w, r, "/expenses", http.StatusSeeOther)
			return
		}
		if date == "" {
			if !usedOCR {
				fmt.Println("no date found in cheque")
				http.Redirect(w, r, "/expenses", http.StatusSeeOther)
				return
			}
			date = time.Now().Format("2006-01-02")
			fmt.Println("no date in scan, using today:", date)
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
