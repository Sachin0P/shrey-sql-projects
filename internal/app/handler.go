package app

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"stock-portfolio-dbms/internal/db"
)

type Handler struct {
	store *db.Store
	tmpl  *template.Template
}

type PageData struct {
	Title      string
	Message    string
	Error      string
	Stats      db.DashboardStats
	Investors  []db.Investor
	Stocks     []db.Stock
	Holdings   []db.Holding
	Trades     []db.Trade
	Sectors    []db.SectorReport
	InvestorID int64
}

func NewHandler(store *db.Store) *Handler {
	t, err := parseTemplates()
	if err != nil {
		panic(err)
	}
	return &Handler{store: store, tmpl: t}
}

func parseTemplates() (*template.Template, error) {
	patterns := []string{
		filepath.Join("templates", "*.html"),
	}

	// Also try relative to the executable's directory.
	if exe, err := os.Executable(); err == nil {
		patterns = append(patterns, filepath.Join(filepath.Dir(exe), "templates", "*.html"))
	}

	for _, p := range patterns {
		matches, err := filepath.Glob(p)
		if err != nil {
			continue
		}
		if len(matches) == 0 {
			continue
		}
		return template.ParseGlob(p)
	}
	return nil, fmt.Errorf("no templates found (tried: %q)", patterns)
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.dashboard)
	mux.HandleFunc("/investors/add", h.addInvestor)
	mux.HandleFunc("/stocks/add", h.addStock)
	mux.HandleFunc("/trade", h.tradePage)
	mux.HandleFunc("/trade/buy", h.buy)
	mux.HandleFunc("/trade/sell", h.sell)
	mux.HandleFunc("/transactions", h.transactions)
	mux.HandleFunc("/reports", h.reports)
}

func (h *Handler) render(w http.ResponseWriter, name string, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	stats, err := h.store.Dashboard()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	investors, err := h.store.Investors()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	stocks, err := h.store.Stocks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	trades, err := h.store.RecentTrades(10)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Title:     "Dashboard",
		Message:   r.URL.Query().Get("msg"),
		Error:     r.URL.Query().Get("err"),
		Stats:     stats,
		Investors: investors,
		Stocks:    stocks,
		Trades:    trades,
	}
	h.render(w, "dashboard.html", data)
}

func (h *Handler) addInvestor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/?err=invalid+form", http.StatusSeeOther)
		return
	}

	err := h.store.AddInvestor(db.Investor{
		Name:  r.FormValue("name"),
		Email: r.FormValue("email"),
		Phone: r.FormValue("phone"),
		DOB:   r.FormValue("dob"),
		PAN:   r.FormValue("pan"),
	})
	if err != nil {
		http.Redirect(w, r, "/?err="+urlQ(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?msg=Investor+added", http.StatusSeeOther)
}

func (h *Handler) addStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/?err=invalid+form", http.StatusSeeOther)
		return
	}

	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil {
		http.Redirect(w, r, "/?err=invalid+price", http.StatusSeeOther)
		return
	}

	err = h.store.AddStock(db.Stock{
		Symbol:  r.FormValue("symbol"),
		Name:    r.FormValue("name"),
		Sector:  r.FormValue("sector"),
		Current: price,
	})
	if err != nil {
		http.Redirect(w, r, "/?err="+urlQ(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?msg=Stock+added", http.StatusSeeOther)
}

func (h *Handler) tradePage(w http.ResponseWriter, r *http.Request) {
	investors, err := h.store.Investors()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	stocks, err := h.store.Stocks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var holdings []db.Holding
	var investorID int64
	if id := r.URL.Query().Get("investor_id"); id != "" {
		investorID, _ = strconv.ParseInt(id, 10, 64)
		holdings, _ = h.store.HoldingsByInvestor(investorID)
	}

	data := PageData{
		Title:      "Trade",
		Message:    r.URL.Query().Get("msg"),
		Error:      r.URL.Query().Get("err"),
		Investors:  investors,
		Stocks:     stocks,
		Holdings:   holdings,
		InvestorID: investorID,
	}
	h.render(w, "trade.html", data)
}

func (h *Handler) buy(w http.ResponseWriter, r *http.Request) {
	h.tradeAction(w, r, "BUY")
}

func (h *Handler) sell(w http.ResponseWriter, r *http.Request) {
	h.tradeAction(w, r, "SELL")
}

func (h *Handler) tradeAction(w http.ResponseWriter, r *http.Request, transType string) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/trade", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/trade?err=invalid+form", http.StatusSeeOther)
		return
	}

	investorID, err := strconv.ParseInt(r.FormValue("investor_id"), 10, 64)
	if err != nil {
		http.Redirect(w, r, "/trade?err=invalid+investor", http.StatusSeeOther)
		return
	}
	stockID, err := strconv.ParseInt(r.FormValue("stock_id"), 10, 64)
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/trade?investor_id=%d&err=invalid+stock", investorID), http.StatusSeeOther)
		return
	}
	qty, err := strconv.ParseInt(r.FormValue("quantity"), 10, 64)
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/trade?investor_id=%d&err=invalid+quantity", investorID), http.StatusSeeOther)
		return
	}
	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/trade?investor_id=%d&err=invalid+price", investorID), http.StatusSeeOther)
		return
	}

	if transType == "BUY" {
		err = h.store.Buy(investorID, stockID, qty, price)
	} else {
		err = h.store.Sell(investorID, stockID, qty, price)
	}
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/trade?investor_id=%d&err=%s", investorID, urlQ(err.Error())), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/trade?investor_id=%d&msg=%s+executed", investorID, transType), http.StatusSeeOther)
}

func (h *Handler) transactions(w http.ResponseWriter, r *http.Request) {
	trades, err := h.store.RecentTrades(200)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.render(w, "transactions.html", PageData{Title: "Transactions", Trades: trades})
}

func (h *Handler) reports(w http.ResponseWriter, r *http.Request) {
	sectors, err := h.store.SectorWiseReport()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.render(w, "reports.html", PageData{Title: "Reports", Sectors: sectors})
}

func urlQ(v string) string {
	return url.QueryEscape(v)
}
