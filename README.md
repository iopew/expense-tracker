# expense-tracker

Grocery expense tracker in Go — stdlib `net/http` + `html/template` + SQLite. A learning project: backend fundamentals by building.

## Status

Milestones 1–4 done:

- SQLite store (`Open/Add/List/Summary/Delete`) — the only SQL in the repo
- server-rendered list page with add/delete round-trips
- date-range filters + inline summary
- **Korzinka cheque PDF upload → parse → auto-add** each item, stamped with the cheque's date, validated by a sum-vs-total golden check before anything is stored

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
| `POST /expenses/cheque` | multipart PDF upload → parse → add items |

## Structure

```
cmd/expense/    main: store.Open + mux routes
cmd/pdfprove/   parser proving bench (frozen as historical record)
internal/model/ Expense, Summary structs
internal/store/ ALL SQL lives here
internal/web/   handlers.go (handlers) · cheque.go (parseCheque + patterns)
web/templates/  list.html
testdata/       sample cheque PDF
```

## Data model

`expenses(id, description TEXT, amount INTEGER whole so'm, date TEXT ISO-8601, source TEXT 'manual'|'cheque')`

Money is integer so'm only — no tiyin, no floats.

## Parser (`internal/web/cheque.go`)

Upload → measure size via `Seek(0, io.SeekEnd)` → rewind → `ledongthuc/pdf` extracts text per page → `parseCheque` walks lines with four package-level compiled patterns (date, item number, `= money`, bare money) → golden check `sum == total` → items auto-added.

Korzinka-specific by design; other markets are unsupported (for now).

## Dependencies

- `modernc.org/sqlite` — pure Go, no cgo
- `github.com/ledongthuc/pdf`

## Conventions

- SQL only in `internal/store/`
- every mutation ends in a 303 redirect
- `log.Fatal` only in `main`
- handler errors: print + redirect + return
