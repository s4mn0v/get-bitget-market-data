package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

type BitgetRes struct {
	Code string     `json:"code"`
	Data [][]string `json:"data"`
}

func fetch(symbol, tf, start, end string, limit int) {
	url := fmt.Sprintf("https://api.bitget.com/api/v2/mix/market/candles?symbol=%s&productType=USDT-FUTURES&granularity=%s&limit=%d", symbol, tf, limit)
	if start != "" { url += "&startTime=" + start }
	if end != "" { url += "&endTime=" + end }

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("%s: Network error\n", tf)
		return
	}
	defer resp.Body.Close()

	var r BitgetRes
	json.NewDecoder(resp.Body).Decode(&r)

	if r.Code != "00000" || len(r.Data) == 0 {
		fmt.Printf("%s: API error or no data\n", tf)
		return
	}

	// Ensure data directory exist
	os.MkdirAll("data", 0755)

	f, _ := os.Create("data/" + tf + ".csv")
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	// Header
	w.Write([]string{"UnixMS", "Open", "High", "Low", "Close", "BaseVol", "QuoteVol"})

	// Save rows
	for _, row := range r.Data {
		w.Write(row)
	}

	fmt.Printf("File %s.csv saved. Rows: %d\n", tf, len(r.Data))
}

func main() {
	sym := flag.String("symbol", "BTCUSDT", "Trading pair")
	flag.Parse()

	now := fmt.Sprintf("%d", time.Now().UnixMilli())
	past90 := fmt.Sprintf("%d", time.Now().AddDate(0, 0, -90).UnixMilli())

	// 4H: 90 days fits in one request (90*6 = 540 candles)
	fetch(*sym, "4H", past90, now, 1000)

	// 1H: Max limit in one request (1000 candles = 41.6 days)
	fetch(*sym, "1H", "", now, 1000)
}
