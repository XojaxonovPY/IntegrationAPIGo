package apps

import (
	"BackendProject/db"
	"BackendProject/schema"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const message500 = "Some problems with loading dataset"
const tickerError = "Ticker is required"

func getPrices(c *gin.Context, currencyPrices []db.CurrencyPrice) {
	response := make([]schema.CurrencyResponse, 0, len(currencyPrices))
	for _, price := range currencyPrices {
		response = append(response, schema.CurrencyResponse{
			Id:        price.Id,
			Ticker:    price.Ticker,
			Price:     price.Price,
			Timestamp: price.Timestamp,
		})
	}
	c.JSON(http.StatusOK, response)
}

// @Produce 	json
// @Success 	200 {arr	ay} schema.CurrencyResponse
// @Failure 	500 {object} map[string]string
// @Router 		/get/all/prices [get]
func GetAllPrice(c *gin.Context) {
	var currencyPrices = []db.CurrencyPrice{}
	if err := db.DB.Find(&currencyPrices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": message500})
		return
	}
	getPrices(c, currencyPrices)
}

// @Produce 	json
// @Success 	200 {array} schema.CurrencyResponse
// @Param 		ticker query string true "Ticker name (btc_usd, eth_usd)"
// @Param 		start_time query int64 true "Unix time will be"
// @Param 		end_time query int64 true "Unix time will be"
// @Failure 	400 {object} map[string]string
// @Failure 	400 {object} map[string]string
// @Failure 	400 {object} map[string]string
// @Failure 	500 {object} map[string]string
// @Router 		/get/filtered/prices [get]
func GetFilteredPrices(c *gin.Context) {
	var currencyPrices = []db.CurrencyPrice{}
	ticker := c.Query("ticker")
	startTime, err := strconv.ParseInt(c.Query("start_time"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "start_time required and start_time must be an integer"})
		return
	}
	endTime, err := strconv.ParseInt(c.Query("end_time"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "end_time required and end_time must be an integer"})
		return
	}
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": tickerError})
		return
	}
	err = db.DB.Where("ticker =? AND timestamp >= ? AND timestamp <= ?", ticker, startTime, endTime).
		Find(&currencyPrices).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": message500})
		return
	}
	getPrices(c, currencyPrices)

}

// @Produce 	json
// @Param 		ticker query string true "Ticker name (btc_usd, eth_usd)"
// @Success 	200 {array} schema.CurrencyResponse
// @Failure 	400 {object} map[string]string
// @Failure 	404 {object} map[string]string
// @Failure 	500 {object} map[string]string
// @Router 		/get/latest/prices [get]
func GetLatestPrice(c *gin.Context) {
	var currencPrices = []db.CurrencyPrice{}
	ticker := c.Query("ticker")
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": tickerError})
		return
	}
	if err := db.DB.Where("ticker = ?", ticker).Find(&currencPrices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": message500})
		return
	}
	if len(currencPrices) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Tickers dataset not found"})
		return
	}
	response := make([]schema.CurrencyResponse, len(currencPrices))
	for i, price := range currencPrices {
		response[i] = schema.CurrencyResponse{
			Id:        price.Id,
			Ticker:    price.Ticker,
			Price:     price.Price,
			Timestamp: price.Timestamp,
		}
	}
	c.JSON(http.StatusOK, response)
}
