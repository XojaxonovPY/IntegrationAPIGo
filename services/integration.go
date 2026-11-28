package services

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

type DeribitClient struct {
	BaseUrl string
	timeout int8
}

func (dc DeribitClient) FetchIndexPrice(client *resty.Client, ticker string) *map[string]any {
	var data map[string]any
	url := fmt.Sprintf("%v/public/get_index_price", dc.BaseUrl)
	_, err := client.R().
		SetQueryParam("index_name", ticker).
		SetResult(&data).
		Get(url)
	if err != nil {
		log.Fatalf("Error on sending request: %v", err)
	}
	apiErrors, exists := data["error"]
	if exists && apiErrors != nil {
		return nil
	}
	timestamp := data["usIn"]
	result, ok := data["result"].(map[string]any)
	fmt.Println(data)
	if !ok {
		log.Fatalf("Result value is not found%v", err)
		return nil
	}
	return &map[string]any{
		"ticker":    ticker,
		"timestamp": int64(timestamp.(float64)),
		"price":     result["index_price"].(float64),
	}
}

func (dc DeribitClient) FetchMultiplePrices(tickers [2]string) []map[string]any {
	var wg sync.WaitGroup
	var mu sync.Mutex
	client := resty.New().SetTimeout(time.Duration(dc.timeout) * time.Second)
	var currencData []map[string]any
	for _, ticker := range tickers {
		cleanTicker := strings.ToLower(strings.TrimSpace(ticker))
		wg.Add(1)
		go func(ticker string) {
			defer wg.Done()
			res := dc.FetchIndexPrice(client, ticker)
			if res != nil {
				mu.Lock()
				currencData = append(currencData, *res)
				mu.Unlock()
			}
		}(cleanTicker)
	}
	wg.Wait()
	return currencData
}
