package schema

type CurrencyResponse struct {
	Id        uint    `json:"id"`
	Ticker    string  `json:"ticker"`
	Price     float64 `json:"price"`
	Timestamp int64   `json:"timestamp"`
}
