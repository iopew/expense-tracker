# expense-tracker

Grocery expense tracker in Go — stdlib `net/http` + `html/template` + SQLite. A learning project: backend fundamentals by building.

## Status

Milestones 1–5 done. Branches: `main` = **tesseract-only** (offline, `sips 1200` + `tesseract -l eng`), `feature/gemini` = **Gemini-only** (direct bytes → `gemini-3.6-flash` ready-JSON, no `sips`, no temp files).

- SQLite store (`Open/Add/List/Summary/Delete`) — the only SQL in the repo
- server-rendered list page with add/delete round-trips
- date-range filters + inline summary
- **Korzinka cheque PDF upload → parse → auto-add** each item, stamped with the cheque's date, validated by a sum-vs-total golden check
- **Scanned cheques**: hardened parser (tolerant opener `[.,]`, separator `[-=]`, case-proof flag, trailing-money `endMoney`, same-line Kefir hunt, Yorma `endMoney` tail), magic-bytes sniff (`%PDF` → `ledongthuc/pdf`, else → OCR), `sips` removed on `feature/gemini` — direct `data []byte` to Gemini

## Run

```sh
go run ./cmd/expense
# open http://localhost:8080/expenses
```

## Routes (`cmd/expense/main.go`)

| Route | What |
|---|---|
| `GET /hello` | sanity ping |
| `GET /expenses` | list + filters (`?from=&to=`) + summary block |
| `POST /expenses/add` | manual add |
| `POST /expenses/delete` | delete by id |
| `POST /expenses/cheque` | multipart PDF/image upload → extract → add items (PDF → `GetPlainText` or Gemini; image → Gemini `data []byte`) |

## Structure

```
cmd/expense/    main: store.Open + mux routes
cmd/pdfprove/   parser proving bench (frozen)
internal/model/ Expense, Summary structs
internal/store/ ALL SQL lives here
internal/web/   handlers.go (peek + 3 kitchens) · cheque.go (parseCheque) · gemini.go (feature/gemini only, Gemini 3.6 Flash direct bytes)
web/templates/  list.html (accept="image/*,application/pdf")
testdata/       sample cheque PDF
```

Branches: `main` (tesseract-only, offline) and `feature/gemini` (Gemini-only, direct `data []byte`, no `sips`/temp files). Switch via `git checkout`.

## Data model

`expenses(id, description TEXT, amount INTEGER whole so'm, date TEXT ISO-8601, source TEXT 'manual'|'cheque')`

Money is integer so'm only — no tiyin, no floats.

## Parser (`internal/web/cheque.go` + `gemini.go` on feature)

Upload → `peek` magic bytes (`http.DetectContentType`):
- `application/pdf` with text → `ledongthuc/pdf` → `parseCheque` (5 hardened bites: `[.,]`, `[-=]`, case-proof, `endMoney` trailing/glued total, same-line Kefir `endMoney` + Yorma tail, sips 1200 removed on Gemini) → `sum == total` or `mismatch` bounce
- `isPDF` with empty text (scanned PDF) or `image/*` → direct `data []byte` → `geminiExtract(data)` (`gemini-3.6-flash`, any-store prompt, `map[string]interface{}` → `json.Marshal`, `GEMINI_API_KEY` via `.env` gitignored, `temperature 0.1`) → ready `{"date","items","total"}` → `st.Add` direct, `2025-2027` year guard or fallback to `time.Now()`

`main` keeps the regex path (tesseract removed on feature/gemini, pure Gemini direct bytes).

## Dependencies

- `modernc.org/sqlite` — pure Go, no cgo
- `github.com/ledongthuc/pdf` — `main` and `feature/gemini` (PDF text)
- `gemini-3.6-flash` via `net/http` + `encoding/base64` — `feature/gemini` only, free tier 1,500 req/day

## Conventions

- SQL only in `internal/store/`
- every mutation ends in a 303 redirect
- `log.Fatal` only in `main`
- handler errors: print + redirect + return
