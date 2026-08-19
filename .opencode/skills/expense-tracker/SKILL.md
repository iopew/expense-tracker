---
name: expense-tracker
description: The expense-tracker Go learning project — tutoring partnership rules, code conventions, and the verification ritual. Use when working on the expense-tracker repo (milestones, handlers, store, templates, routes) or its notes (Golang vault + Expense-tracker notes folder).
---

# Expense-tracker tutoring project

## Division of labor

- The user writes 100% of the project code. The agent NEVER writes project code — it navigates (maps, patterns, what exactly to type), explains concepts, and reviews.
- The agent may write: Obsidian notes, this skill, teaching demos under the temp dir, and run verification commands.
- When the user says "i don't understand": start fresh, explain from zero with a concrete tiny example, then ask which step breaks.

## Teaching style

- Examples first, concepts anchored to the project; no water; compact.
- Prove concepts with small runnable demos in the temp dir (redirect, template fields, init, time).
- Practice offers are optional; the user often skips them.

## Verification ritual (agent's job after user changes)

1. `go build ./... && go vet ./... && gofmt -l .` inside the repo
2. If a server runs: curl `localhost:8080/expenses` (and `?from=&to=` variants)
3. Verify against the database: `sqlite3 expense.db "SELECT ..."`
4. Remind the user to RESTART the server after edits — a running process is a frozen snapshot; the file's mtime vs process start time reveals stale servers.

## Code conventions (drilled since milestone 1)

- Always print the ACTUAL err: `fmt.Println("failed to do:", err)`
- Early return after every guard — never continue with zero values past a failed parse
- `strconv.ParseInt(x, 10, 64)` for amounts and ids
- ISO dates `2006-01-02` everywhere; `time.Parse`/`time.Format` with the reference date
- SQL lives ONLY in `internal/store/`; handlers never touch SQL
- Every mutation (POST) ends in `http.Redirect(w, r, "/expenses", http.StatusSeeOther)`; POST for mutations, GET for reads
- Routes: `mux.HandleFunc("METHOD /path", web.Handler(st))`; factory pattern: ListPage/AddExpense/DeleteExpense return closures capturing `*store.Store`
- Templates: `html/template` auto-escapes; `{{.Field}}` lookups are case-sensitive, exported fields only
- gofmt-clean; no comments unless asked

## Project shape

- Module `expense-tracker`; `internal/{model,store,web}`, `cmd/expense`, `cmd/prove`, `web/templates/list.html`
- `store.Open("expense.db")` resolves relative to the working directory
- `expense.db` is gitignored — deleting the file deletes the data; the file IS the data

## Notes (agent's job)

- Vault: `~/Documents/learning/golang` (curriculum notes); project notes: `~/Documents/Learning/Expense-tracker` (00–03)
- Milestone state lives in `01 - Milestones.md` — update the table + checklists when a milestone closes; journal entries in `02 - Journal.md` per work session
- Notes conventions: blockquote metadata, `[[#Section]]` TOC wikilinks, numbered sections, callouts, cheatsheet second-to-last, Previous/Next footer; ALL code fences ` ```go `

## Commits

- The user makes their own commits; suggested shape: `milestone N: what (tech)`
- Each milestone = at least one commit