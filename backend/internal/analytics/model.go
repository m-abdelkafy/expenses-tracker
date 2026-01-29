package analytics

type CategorySpending struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Color      string  `json:"color"`
	Amount     float64 `json:"amount"`
	Percentage float64 `json:"percentage"`
}

type CategoryBreakdownResponse struct {
	TotalSpent float64            `json:"total_spent"`
	Period     Period             `json:"period"`
	Categories []CategorySpending `json:"categories"`
}

type Period struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type DailySpendingItem struct {
	Date       string                   `json:"date"`
	Total      float64                  `json:"total"`
	ByCategory []CategoryDailySpending  `json:"by_category,omitempty"`
}

type CategoryDailySpending struct {
	CategoryID int64   `json:"category_id"`
	Amount     float64 `json:"amount"`
}

type DailySpendingResponse struct {
	Period        Period              `json:"period"`
	DailySpending []DailySpendingItem `json:"daily_spending"`
	AverageDaily  float64             `json:"average_daily"`
	HighestDay    DayAmount           `json:"highest_day"`
	LowestDay     DayAmount           `json:"lowest_day"`
}

type DayAmount struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
}

type SummaryResponse struct {
	Period           Period  `json:"period"`
	TotalSpent       float64 `json:"total_spent"`
	TransactionCount int     `json:"transaction_count"`
	AverageDaily     float64 `json:"average_daily"`
	TopCategory      string  `json:"top_category"`
	TopCategorySpent float64 `json:"top_category_spent"`
}
