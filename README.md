# Stock Portfolio and Trading Management System (Go + SQLite)

This project implements the DBMS synopsis as a working web application using **Go** and **SQLite**.

## Features

- Investor management (create and list investors)
- Stock master (create and list stocks)
- Buy/Sell transaction execution
- Automatic holdings update after each trade
- Sell validation (cannot sell more than current quantity)
- Transaction log records
- Dashboard metrics (investors, stocks, trades, portfolio market value)
- Reports module (sector-wise investment and unrealized P/L)

## Tech Stack

- Backend: Go (`net/http`, `database/sql`)
- Database: SQLite (`modernc.org/sqlite` driver)
- Frontend: Server-rendered HTML templates + CSS

## Project Structure

- `cmd/app/main.go`: app entrypoint
- `internal/db/store.go`: schema, data access, transactional BUY/SELL logic
- `internal/app/handler.go`: HTTP handlers and route wiring
- `templates/*.html`: UI pages
- `static/styles.css`: styling
- `SYNOPSIS_UPDATED.md`: updated synopsis aligned to implementation

## Database Schema (implemented)

- `investors`
- `stocks`
- `portfolios`
- `holdings`
- `trades`
- `transaction_logs`

## Run Locally

1. Install Go 1.22+.
2. From project root:

```bash
go mod tidy
go run ./cmd/app
```

3. Open `http://localhost:8080`.

Optional database path:

```bash
DB_PATH=custom.db go run ./cmd/app
```

On PowerShell:

```powershell
$env:DB_PATH='custom.db'
go run ./cmd/app
```

## How to Use

1. Add at least one investor from the Dashboard.
2. Add stocks with current price.
3. Go to Trade page and execute BUY/SELL.
4. View holdings on Trade page by selecting an investor.
5. Open Transactions and Reports pages for analysis.

## Notes

- The original synopsis was SQL/PLSQL focused. This implementation maps those requirements to Go service logic and SQLite transactions.
- ACID behavior is handled using SQL transactions (`BEGIN`, `COMMIT`, automatic rollback on error via Go `defer tx.Rollback()`).

## Suggested Future Enhancements

- Authentication and role-based access (Admin/User)
- Price history table and charts
- Realized P/L report and downloadable CSV
- Unit/integration tests for transaction edge cases
