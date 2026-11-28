package services

import (
	"BackendProject/core"
	"BackendProject/db"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

func FetchAndSave(gormDB *gorm.DB) {
	client := DeribitClient{
		BaseUrl: core.LoadConfig().BaseUrl,
		timeout: 10,
	}
	tickers := [2]string{"btc_usd", "eth_usd"}
	currenciesData := client.FetchMultiplePrices(tickers)
	if len(currenciesData) == 0 {
		return
	}
	var records = []db.CurrencyPrice{}
	for _, currency := range currenciesData {
		records = append(records, db.CurrencyPrice{
			Ticker:    currency["ticker"].(string),
			Price:     currency["price"].(float64),
			Timestamp: currency["timestamp"].(int64),
		})
	}
	err := gormDB.Create(&records).Error
	if err != nil {
		log.Fatalf("Error creating records: %v", err)
		return
	}
	fmt.Println("Records created")
}

func FetchCryptoPrice(db *gorm.DB) {
	ticker := time.NewTicker(time.Minute * 1)
	defer ticker.Stop()
	for range ticker.C {
		FetchAndSave(db)
	}
}
