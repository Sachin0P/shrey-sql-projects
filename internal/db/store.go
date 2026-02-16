package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

type Investor struct {
	ID    int64
	Name  string
	Email string
	Phone string
	DOB   string
	PAN   string
}

type Stock struct {
	ID      int64
	Symbol  string
	Name    string
	Sector  string
	Current float64
}

type Holding struct {
	Symbol   string
	Name     string
	Quantity int64
	AvgPrice float64
	LTP      float64
	Value    float64
	PnL      float64
}

type Trade struct {
	ID         int64
	InvestorID int64
	Investor   string
	StockID    int64
	Symbol     string
	Type       string
	Quantity   int64
	Price      float64
	Date       string
}

type DashboardStats struct {
	Investors   int64
	Stocks      int64
	Trades      int64
	PortfolioMV float64
}

type SectorReport struct {
	Sector     string
	Invested   float64
	Current    float64
	Unrealized float64
	StockCount int64
}

func Open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return nil, err
	}

	return &Store{DB: db}, nil
}

func (s *Store) Close() error {
	return s.DB.Close()
}

func (s *Store) Migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS investors (
    investor_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    phone TEXT,
    dob TEXT,
    pan_no TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS stocks (
    stock_id INTEGER PRIMARY KEY AUTOINCREMENT,
    symbol TEXT NOT NULL UNIQUE,
    stock_name TEXT NOT NULL,
    sector TEXT NOT NULL,
    current_price REAL NOT NULL CHECK (current_price >= 0)
);

CREATE TABLE IF NOT EXISTS portfolios (
    portfolio_id INTEGER PRIMARY KEY AUTOINCREMENT,
    investor_id INTEGER NOT NULL,
    portfolio_name TEXT NOT NULL,
    created_date TEXT NOT NULL DEFAULT (datetime('now')),
    UNIQUE(investor_id, portfolio_name),
    FOREIGN KEY (investor_id) REFERENCES investors(investor_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS holdings (
    holding_id INTEGER PRIMARY KEY AUTOINCREMENT,
    portfolio_id INTEGER NOT NULL,
    stock_id INTEGER NOT NULL,
    total_quantity INTEGER NOT NULL DEFAULT 0 CHECK (total_quantity >= 0),
    avg_buy_price REAL NOT NULL DEFAULT 0 CHECK (avg_buy_price >= 0),
    UNIQUE(portfolio_id, stock_id),
    FOREIGN KEY (portfolio_id) REFERENCES portfolios(portfolio_id) ON DELETE CASCADE,
    FOREIGN KEY (stock_id) REFERENCES stocks(stock_id)
);

CREATE TABLE IF NOT EXISTS trades (
    trade_id INTEGER PRIMARY KEY AUTOINCREMENT,
    investor_id INTEGER NOT NULL,
    stock_id INTEGER NOT NULL,
    trans_type TEXT NOT NULL CHECK (trans_type IN ('BUY','SELL')),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price REAL NOT NULL CHECK (price > 0),
    trans_date TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (investor_id) REFERENCES investors(investor_id) ON DELETE CASCADE,
    FOREIGN KEY (stock_id) REFERENCES stocks(stock_id)
);

CREATE TABLE IF NOT EXISTS transaction_logs (
    log_id INTEGER PRIMARY KEY AUTOINCREMENT,
    trade_id INTEGER NOT NULL,
    log_message TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (trade_id) REFERENCES trades(trade_id) ON DELETE CASCADE
);
`

	_, err := s.DB.Exec(schema)
	return err
}

func (s *Store) EnsureDefaultPortfolio(investorID int64) (int64, error) {
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO portfolios (investor_id, portfolio_name) VALUES (?, 'Primary')`, investorID)
	if err != nil {
		return 0, err
	}

	var pid int64
	err = s.DB.QueryRow(`SELECT portfolio_id FROM portfolios WHERE investor_id = ? AND portfolio_name = 'Primary'`, investorID).Scan(&pid)
	return pid, err
}

func (s *Store) AddInvestor(v Investor) error {
	res, err := s.DB.Exec(
		`INSERT INTO investors(name, email, phone, dob, pan_no) VALUES(?, ?, ?, ?, ?)`,
		v.Name, v.Email, v.Phone, v.DOB, v.PAN,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	_, err = s.EnsureDefaultPortfolio(id)
	return err
}

func (s *Store) AddStock(v Stock) error {
	_, err := s.DB.Exec(
		`INSERT INTO stocks(symbol, stock_name, sector, current_price) VALUES(?, ?, ?, ?)`,
		v.Symbol, v.Name, v.Sector, v.Current,
	)
	return err
}

func (s *Store) UpdateStockPrice(stockID int64, price float64) error {
	_, err := s.DB.Exec(`UPDATE stocks SET current_price = ? WHERE stock_id = ?`, price, stockID)
	return err
}

func (s *Store) Investors() ([]Investor, error) {
	rows, err := s.DB.Query(`SELECT investor_id, name, email, phone, IFNULL(dob,''), IFNULL(pan_no,'') FROM investors ORDER BY investor_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Investor{}
	for rows.Next() {
		var v Investor
		if err := rows.Scan(&v.ID, &v.Name, &v.Email, &v.Phone, &v.DOB, &v.PAN); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) Stocks() ([]Stock, error) {
	rows, err := s.DB.Query(`SELECT stock_id, symbol, stock_name, sector, current_price FROM stocks ORDER BY symbol`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Stock{}
	for rows.Next() {
		var v Stock
		if err := rows.Scan(&v.ID, &v.Symbol, &v.Name, &v.Sector, &v.Current); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) HoldingsByInvestor(investorID int64) ([]Holding, error) {
	q := `
SELECT st.symbol, st.stock_name, h.total_quantity, h.avg_buy_price, st.current_price,
       (h.total_quantity * st.current_price) AS current_value,
       ((st.current_price - h.avg_buy_price) * h.total_quantity) AS pnl
FROM holdings h
JOIN portfolios p ON p.portfolio_id = h.portfolio_id
JOIN stocks st ON st.stock_id = h.stock_id
WHERE p.investor_id = ? AND h.total_quantity > 0
ORDER BY st.symbol`
	rows, err := s.DB.Query(q, investorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Holding{}
	for rows.Next() {
		var v Holding
		if err := rows.Scan(&v.Symbol, &v.Name, &v.Quantity, &v.AvgPrice, &v.LTP, &v.Value, &v.PnL); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) RecentTrades(limit int64) ([]Trade, error) {
	q := `
SELECT t.trade_id, t.investor_id, i.name, t.stock_id, s.symbol, t.trans_type, t.quantity, t.price, t.trans_date
FROM trades t
JOIN investors i ON i.investor_id = t.investor_id
JOIN stocks s ON s.stock_id = t.stock_id
ORDER BY t.trade_id DESC
LIMIT ?`
	rows, err := s.DB.Query(q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Trade{}
	for rows.Next() {
		var v Trade
		if err := rows.Scan(&v.ID, &v.InvestorID, &v.Investor, &v.StockID, &v.Symbol, &v.Type, &v.Quantity, &v.Price, &v.Date); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) Dashboard() (DashboardStats, error) {
	var d DashboardStats
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM investors`).Scan(&d.Investors); err != nil {
		return d, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM stocks`).Scan(&d.Stocks); err != nil {
		return d, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM trades`).Scan(&d.Trades); err != nil {
		return d, err
	}
	if err := s.DB.QueryRow(`
SELECT IFNULL(SUM(h.total_quantity * s.current_price), 0)
FROM holdings h
JOIN stocks s ON s.stock_id = h.stock_id`).Scan(&d.PortfolioMV); err != nil {
		return d, err
	}
	return d, nil
}

func (s *Store) SectorWiseReport() ([]SectorReport, error) {
	q := `
SELECT s.sector,
       IFNULL(SUM(h.total_quantity * h.avg_buy_price), 0) AS invested,
       IFNULL(SUM(h.total_quantity * s.current_price), 0) AS current,
       IFNULL(SUM((s.current_price - h.avg_buy_price) * h.total_quantity), 0) AS unrealized,
       COUNT(DISTINCT s.stock_id) AS stock_count
FROM holdings h
JOIN stocks s ON s.stock_id = h.stock_id
WHERE h.total_quantity > 0
GROUP BY s.sector
ORDER BY unrealized DESC`
	rows, err := s.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []SectorReport{}
	for rows.Next() {
		var v SectorReport
		if err := rows.Scan(&v.Sector, &v.Invested, &v.Current, &v.Unrealized, &v.StockCount); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) Buy(investorID, stockID, qty int64, price float64) error {
	if qty <= 0 || price <= 0 {
		return errors.New("quantity and price must be positive")
	}
	return s.trade(investorID, stockID, "BUY", qty, price)
}

func (s *Store) Sell(investorID, stockID, qty int64, price float64) error {
	if qty <= 0 || price <= 0 {
		return errors.New("quantity and price must be positive")
	}
	return s.trade(investorID, stockID, "SELL", qty, price)
}

func (s *Store) trade(investorID, stockID int64, transType string, qty int64, price float64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var portfolioID int64
	err = tx.QueryRow(`SELECT portfolio_id FROM portfolios WHERE investor_id = ? AND portfolio_name = 'Primary'`, investorID).Scan(&portfolioID)
	if err == sql.ErrNoRows {
		res, e := tx.Exec(`INSERT INTO portfolios (investor_id, portfolio_name, created_date) VALUES (?, 'Primary', ?)`, investorID, time.Now().Format(time.RFC3339))
		if e != nil {
			return e
		}
		portfolioID, err = res.LastInsertId()
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	var holdID int64
	var currentQty int64
	var avg float64
	err = tx.QueryRow(
		`SELECT holding_id, total_quantity, avg_buy_price FROM holdings WHERE portfolio_id = ? AND stock_id = ?`,
		portfolioID, stockID,
	).Scan(&holdID, &currentQty, &avg)
	if err == sql.ErrNoRows {
		res, e := tx.Exec(`INSERT INTO holdings (portfolio_id, stock_id, total_quantity, avg_buy_price) VALUES (?, ?, 0, 0)`, portfolioID, stockID)
		if e != nil {
			return e
		}
		holdID, err = res.LastInsertId()
		if err != nil {
			return err
		}
		currentQty = 0
		avg = 0
	} else if err != nil {
		return err
	}

	if transType == "SELL" && qty > currentQty {
		return fmt.Errorf("insufficient holdings: owned=%d requested=%d", currentQty, qty)
	}

	res, err := tx.Exec(
		`INSERT INTO trades(investor_id, stock_id, trans_type, quantity, price, trans_date) VALUES (?, ?, ?, ?, ?, datetime('now'))`,
		investorID, stockID, transType, qty, price,
	)
	if err != nil {
		return err
	}
	tradeID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	newQty := currentQty
	newAvg := avg
	if transType == "BUY" {
		totalCost := (float64(currentQty) * avg) + (float64(qty) * price)
		newQty = currentQty + qty
		newAvg = totalCost / float64(newQty)
	} else {
		newQty = currentQty - qty
		if newQty == 0 {
			newAvg = 0
		}
	}

	_, err = tx.Exec(`UPDATE holdings SET total_quantity = ?, avg_buy_price = ? WHERE holding_id = ?`, newQty, newAvg, holdID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`INSERT INTO transaction_logs(trade_id, log_message) VALUES(?, ?)`, tradeID, "Trade executed successfully")
	if err != nil {
		return err
	}

	_, err = tx.Exec(`UPDATE stocks SET current_price = ? WHERE stock_id = ?`, price, stockID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
