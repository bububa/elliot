package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/bububa/elliot/pkg/yfinance"
	"github.com/bububa/elliot/pkg/yfinance/models"
)

func main() {
	ctx := context.Background()

	// Example 1: Single ticker - get historical data
	fmt.Println("=== Example 1: Historical Data ===")
	ticker, err := yfinance.NewTicker("AAPL")
	if err != nil {
		log.Fatal(err)
	}
	defer ticker.Close()

	history, err := ticker.History(ctx, &models.HistoryOptions{
		Period:   "1mo",
		Interval: "1d",
	})
	if err != nil {
		log.Printf("Failed to get history: %v", err)
	} else {
		fmt.Printf("Symbol: %s\n", history.Symbol)
		fmt.Printf("Currency: %s\n", history.Currency)
		fmt.Printf("Data points: %d\n", len(history.DataPoints))

		if len(history.DataPoints) > 0 {
			for _, v := range history.DataPoints {
				fmt.Println(v)
			}
			latest := history.DataPoints[len(history.DataPoints)-1]
			fmt.Printf("Latest close: %.2f\n", latest.Close)
			fmt.Printf("Latest volume: %d\n", latest.Volume)
		}
	}

	// Example 2: Get company info
	fmt.Println("\n=== Example 2: Company Info ===")
	info, err := ticker.Info(ctx)
	if err != nil {
		log.Printf("Failed to get info: %v", err)
	} else {
		fmt.Printf("Company: %s\n", info.LongName)
		fmt.Printf("Sector: %s\n", info.Sector)
		fmt.Printf("Industry: %s\n", info.Industry)
		fmt.Printf("Market Cap: $%d\n", info.MarketCap)
		fmt.Printf("P/E Ratio: %.2f\n", info.TrailingPE)
	}

	// Example 3: Get real-time quote
	fmt.Println("\n=== Example 3: Real-time Quote ===")
	quote, err := ticker.Quote(ctx)
	if err != nil {
		log.Printf("Failed to get quote: %v", err)
	} else {
		fmt.Printf("Price: %.2f %s\n", quote.RegularMarketPrice, quote.Currency)
		fmt.Printf("Change: %.2f (%.2f%%)\n", quote.RegularMarketChange, quote.RegularMarketChangePercent)
		fmt.Printf("Volume: %d\n", quote.RegularMarketVolume)
		fmt.Printf("52-Week High: %.2f\n", quote.FiftyTwoWeekHigh)
		fmt.Printf("52-Week Low: %.2f\n", quote.FiftyTwoWeekLow)
	}

	// Example 4: Multiple tickers
	fmt.Println("\n=== Example 4: Multiple Tickers ===")
	tickers, err := yfinance.NewTickers("AAPL", "MSFT", "GOOGL")
	if err != nil {
		log.Fatal(err)
	}
	defer tickers.Close()

	quotes, err := tickers.Quotes(ctx)
	if err != nil {
		log.Printf("Failed to get quotes: %v", err)
	} else {
		for symbol, q := range quotes {
			fmt.Printf("%s: $%.2f (%.2f%%)\n", symbol, q.RegularMarketPrice, q.RegularMarketChangePercent)
		}
	}

	// Example 5: Download function
	fmt.Println("\n=== Example 5: Batch Download ===")
	result, err := yfinance.Download(ctx, []string{"AAPL", "MSFT", "GOOGL", "AMZN"}, yfinance.DownloadOptions{
		Period:   "5d",
		Interval: "1d",
		Threads:  3,
	})
	if err != nil {
		log.Printf("Failed to download: %v", err)
	} else {
		for symbol, data := range result.Data {
			fmt.Printf("%s: %d data points\n", symbol, len(data.DataPoints))
		}
		for symbol, err := range result.Errors {
			fmt.Printf("%s: error - %v\n", symbol, err)
		}
	}

	// Example 6: Search
	fmt.Println("\n=== Example 6: Search ===")
	search, err := yfinance.NewSearch("Tesla")
	if err != nil {
		log.Fatal(err)
	}
	defer search.Close()

	results, err := search.Quotes(ctx)
	if err != nil {
		log.Printf("Failed to search: %v", err)
	} else {
		fmt.Printf("Found %d results:\n", len(results))
		for i, r := range results {
			if i >= 5 {
				break
			}
			fmt.Printf("  %s: %s (%s)\n", r.Symbol, r.ShortName, r.QuoteType)
		}
	}

	// Example 7: Options
	fmt.Println("\n=== Example 7: Options ===")
	expirations, err := ticker.Options(ctx)
	if err != nil {
		log.Printf("Failed to get options: %v", err)
	} else {
		fmt.Printf("Found %d expiration dates\n", len(expirations))
		if len(expirations) > 0 {
			fmt.Printf("Next expiration: %s\n", expirations[0].Format("2006-01-02"))

			chain, err := ticker.OptionChain(ctx, expirations[0])
			if err != nil {
				log.Printf("Failed to get option chain: %v", err)
			} else {
				fmt.Printf("Calls: %d, Puts: %d\n", len(chain.Calls), len(chain.Puts))
			}
		}
	}

	// Example 8: Dividends
	fmt.Println("\n=== Example 8: Dividends ===")
	dividends, err := ticker.Dividends(ctx)
	if err != nil {
		log.Printf("Failed to get dividends: %v", err)
	} else {
		fmt.Printf("Found %d dividend payments\n", len(dividends))
		// Show last 3 dividends
		start := max(len(dividends)-3, 0)
		for _, d := range dividends[start:] {
			fmt.Printf("  %s: $%.4f\n", d.Date.Format("2006-01-02"), d.Amount)
		}
	}

	// Example 9: Financial Statements
	fmt.Println("\n=== Example 9: Financial Statements ===")
	incomeStmts, err := ticker.IncomeStatement(ctx)
	if err != nil {
		log.Printf("Failed to get income statement: %v", err)
	} else {
		fmt.Printf("Found %d annual income statements\n", len(incomeStmts))
		if len(incomeStmts) > 0 {
			latest := incomeStmts[0]
			fmt.Printf("Latest period: %s\n", latest.EndDate.Format("2006-01-02"))
			fmt.Printf("Revenue: $%.0f\n", latest.TotalRevenue)
			fmt.Printf("Net Income: $%.0f\n", latest.NetIncome)
		}
	}

	// Example 10: Historical data with date range
	fmt.Println("\n=== Example 10: Custom Date Range ===")
	end := time.Now()
	start := end.AddDate(0, -3, 0) // 3 months ago

	historyRange, err := ticker.History(ctx, &models.HistoryOptions{
		Start:    start,
		End:      end,
		Interval: "1wk", // Weekly data
	})
	if err != nil {
		log.Printf("Failed to get history: %v", err)
	} else {
		fmt.Printf("Weekly data from %s to %s\n", start.Format("2006-01-02"), end.Format("2006-01-02"))
		fmt.Printf("Data points: %d\n", len(historyRange.DataPoints))
	}

	fmt.Println("\n=== Done ===")
}
