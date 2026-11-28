package db

type CurrencyPrice struct {
	Id        uint    `gorm:"primaryKey" json:"id"`
	Ticker    string  `gorm:"type:varchar(30);index;not null" json:"ticker"`
	Price     float64 `gorm:"type:decimal(18,8);not null" json:"price"`
	Timestamp int64   `gorm:"index;not null" json:"timestamp"`
}

func (CurrencyPrice) TableName() string {
	return "currency_price"
}
