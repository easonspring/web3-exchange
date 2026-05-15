// Package main Web3 交易系统服务入口。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/shopspring/decimal"
	"github.com/easonspring/web3-exchange/internal/account/asset"
	"github.com/easonspring/web3-exchange/internal/account/balance"
	"github.com/easonspring/web3-exchange/internal/common/config"
	"github.com/easonspring/web3-exchange/internal/dex/amm"
	"github.com/easonspring/web3-exchange/internal/ledger/entry"
	"github.com/easonspring/web3-exchange/internal/ledger/journal"
	"github.com/easonspring/web3-exchange/internal/matching/engine"
	"github.com/easonspring/web3-exchange/internal/matching/order"
	"github.com/easonspring/web3-exchange/internal/price/index"
	"github.com/easonspring/web3-exchange/internal/price/last"
	"github.com/easonspring/web3-exchange/internal/price/mark"
	"github.com/easonspring/web3-exchange/internal/risk/rules"
	"github.com/easonspring/web3-exchange/pkg/logger"
)

var configPath = flag.String("config", "config/config.yaml", "配置文件路径")

// 全局服务实例（内存模式）
var (
	matchingEngine *engine.Engine
	assetService   *asset.Service
	ledgerService  *entry.Service
	riskEngine     *rules.Engine
	priceIndex     *index.Aggregator
	priceMark      *mark.Calculator
	priceLast      *last.Tracker
	poolManager    *amm.PoolManager
)

func main() {
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal().Err(err).Msg("加载配置失败")
	}

	logger.Init(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output)

	initServices()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	matchingEngine.Start(ctx)

	// HTTP 路由
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/v1/deposit", handleDeposit)
	mux.HandleFunc("/api/v1/orders", handleOrder)
	mux.HandleFunc("/api/v1/orderbook", handleOrderBook)
	mux.HandleFunc("/api/v1/balance", handleBalance)
	mux.HandleFunc("/api/v1/price", handlePrice)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      withCORS(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info().Str("addr", addr).Msg("exchange server started")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("shutting down...")
	matchingEngine.Stop()
	server.Shutdown(ctx)
}

// initServices 初始化内存版服务
func initServices() {
	matchingEngine = engine.New("BTCUSDT", func(trade *engine.TradeResult) {
		logger.Info().
			Int64("taker", trade.TakerOrderID).
			Int64("maker", trade.MakerOrderID).
			Str("price", trade.Price.String()).
			Str("qty", trade.Quantity.String()).
			Msg("trade executed")
		priceLast.Record("BTCUSDT", trade.Price, trade.Quantity)
	})

	balRepo := balance.NewInMemBalanceRepository()
	assetService = asset.NewService(balRepo)

	journalRepo := journal.NewInMemRepository()
	ledgerService = entry.NewService(journalRepo)

	riskEngine = rules.NewEngine()
	riskEngine.AddRule(&rules.Rule{
		Name: "max_order_qty", Type: rules.RuleOrderVolume,
		Enabled: true, Priority: 1,
		Params: map[string]interface{}{"max_quantity": "100"},
	})
	riskEngine.AddRule(&rules.Rule{
		Name: "rate_limit", Type: rules.RuleOrderRate,
		Enabled: true, Priority: 2,
		Params: map[string]interface{}{"max_count": float64(10), "window_seconds": float64(1)},
	})

	priceIndex = index.NewAggregator(30 * time.Second)
	priceMark = mark.NewCalculator()
	priceLast = last.NewTracker(1000)
	poolManager = amm.NewPoolManager()
}

// ─── HTTP Handlers ────────────────────────────────────────

func handleHealth(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, http.StatusOK, map[string]string{"status": "ok", "time": time.Now().String()})
}

// POST /api/v1/deposit — 充值，增加 user 可用余额
// Body: {"user_id":1, "currency":"USDT", "amount":"10000"}
func handleDeposit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "only POST allowed")
		return
	}
	var req struct {
		UserID   int64  `json:"user_id"`
		Currency string `json:"currency"`
		Amount   string `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.UserID <= 0 || req.Currency == "" || req.Amount == "" {
		jsonError(w, http.StatusBadRequest, "user_id, currency, amount are required")
		return
	}

	err := assetService.AddAvailable(r.Context(), req.UserID, req.Currency, req.Amount, balance.AccountTypeSpot, "deposit_http")
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "deposit failed: "+err.Error())
		return
	}

	// 账本记录
	ledgerService.RecordDeposit(r.Context(), "dep_"+strconv.FormatInt(time.Now().UnixNano(), 10), req.UserID, req.Currency, req.Amount, "http_deposit")

	b, _ := assetService.GetBalance(r.Context(), req.UserID, req.Currency, balance.AccountTypeSpot)
	jsonResp(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"user_id":   req.UserID,
		"currency":  req.Currency,
		"deposited": req.Amount,
		"available": b.Available.String(),
		"frozen":    b.Frozen.String(),
	})
}

// POST /api/v1/orders — 下单
func handleOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "only POST allowed")
		return
	}

	var req struct {
		UserID   int64  `json:"user_id"`
		Symbol   string `json:"symbol"`
		Side     string `json:"side"`
		Type     string `json:"type"`
		Price    string `json:"price"`
		Quantity string `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	price, _ := decimal.NewFromString(req.Price)
	qty, _ := decimal.NewFromString(req.Quantity)

	// 风控检查
	rr := riskEngine.CheckOrder(r.Context(), req.UserID, req.Symbol, req.Side, price, qty)
	if !rr.Passed {
		jsonError(w, http.StatusForbidden, "risk: "+rr.Message)
		return
	}

	// 冻结余额
	if req.Side == "buy" {
		freezeAmt := price.Mul(qty)
		if err := assetService.Freeze(r.Context(), req.UserID, "USDT", freezeAmt.String(), balance.AccountTypeSpot, "order_"+strconv.FormatInt(time.Now().UnixNano(), 10)); err != nil {
			jsonError(w, http.StatusBadRequest, "freeze USDT failed: "+err.Error())
			return
		}
	} else {
		if err := assetService.Freeze(r.Context(), req.UserID, req.Symbol[:3], qty.String(), balance.AccountTypeSpot, "order_"+strconv.FormatInt(time.Now().UnixNano(), 10)); err != nil {
			jsonError(w, http.StatusBadRequest, "freeze base failed: "+err.Error())
			return
		}
	}

	// 创建订单
	seq := matchingEngine.NextOrderID()
	var o *order.Order
	switch req.Type {
	case "market":
		o = order.NewMarketOrder(seq, req.UserID, req.Symbol, parseSide(req.Side), qty)
	case "ioc":
		o = order.NewLimitOrderIOC(seq, req.UserID, req.Symbol, parseSide(req.Side), price, qty)
	case "fok":
		o = order.NewLimitOrderFOK(seq, req.UserID, req.Symbol, parseSide(req.Side), price, qty)
	default:
		o = order.NewLimitOrder(seq, req.UserID, req.Symbol, parseSide(req.Side), price, qty)
	}

	matchingEngine.SubmitOrder(o)
	matchingEngine.Flush()

	jsonResp(w, http.StatusOK, map[string]interface{}{
		"order_id": o.ID,
		"status":   orderStatusStr(o.Status),
		"side":     req.Side,
		"price":    req.Price,
		"quantity": req.Quantity,
		"filled":   o.FilledQty.String(),
		"remain":   o.RemainQty.String(),
	})
}

// GET /api/v1/orderbook — 订单簿
func handleOrderBook(w http.ResponseWriter, r *http.Request) {
	snap := matchingEngine.GetOrderBook()
	jsonResp(w, http.StatusOK, snap)
}

// GET /api/v1/balance?user_id=1&currency=USDT — 查询余额
func handleBalance(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	currency := r.URL.Query().Get("currency")
	if userIDStr == "" || currency == "" {
		jsonError(w, http.StatusBadRequest, "user_id and currency required")
		return
	}
	uid, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	b, err := assetService.GetBalance(r.Context(), uid, currency, balance.AccountTypeSpot)
	if err != nil {
		jsonError(w, http.StatusNotFound, "balance not found, please deposit first: "+err.Error())
		return
	}
	jsonResp(w, http.StatusOK, map[string]interface{}{
		"user_id":   b.UserID,
		"currency":  b.Currency,
		"available": b.Available.String(),
		"frozen":    b.Frozen.String(),
		"total":     b.Total().String(),
	})
}

// GET /api/v1/price?symbol=BTCUSDT — 最新价
func handlePrice(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		symbol = "BTCUSDT"
	}
	lastPrice, ok := priceLast.GetLastPrice(symbol)
	resp := map[string]interface{}{"symbol": symbol, "last": nil}
	if ok {
		resp["last"] = lastPrice.String()
	}
	jsonResp(w, http.StatusOK, resp)
}

// ─── Helpers ──────────────────────────────────────────────

func parseSide(s string) order.Side {
	if s == "buy" {
		return order.Buy
	}
	return order.Sell
}

func orderStatusStr(s order.Status) string {
	switch s {
	case order.Pending:
		return "pending"
	case order.Open:
		return "open"
	case order.Filled:
		return "filled"
	case order.Partial:
		return "partial"
	case order.Cancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

func jsonResp(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, code int, msg string) {
	jsonResp(w, code, map[string]string{"error": msg})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
