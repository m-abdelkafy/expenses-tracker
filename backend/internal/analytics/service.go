package analytics

import (
	"sort"
	"time"

	"expenses-tracker/internal/expense"
)

type AnalyticsService struct {
	expenseRepo  *expense.ExpenseRepository
	categoryRepo *expense.CategoryRepository
}

func NewAnalyticsService(expenseRepo *expense.ExpenseRepository, categoryRepo *expense.CategoryRepository) *AnalyticsService {
	return &AnalyticsService{
		expenseRepo:  expenseRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *AnalyticsService) GetCategoryBreakdown(startDate, endDate string) (*CategoryBreakdownResponse, error) {
	// Get all expenses in date range
	expenses, err := s.expenseRepo.GetByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Get all categories
	categories, err := s.categoryRepo.List()
	if err != nil {
		return nil, err
	}

	// Create category map for lookup
	categoryMap := make(map[int64]expense.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	// Aggregate spending by category
	categorySpending := make(map[int64]float64)
	var totalSpent float64

	for _, exp := range expenses {
		categorySpending[exp.CategoryID] += exp.Amount
		totalSpent += exp.Amount
	}

	// Build response
	var result []CategorySpending
	for catID, amount := range categorySpending {
		cat := categoryMap[catID]
		percentage := 0.0
		if totalSpent > 0 {
			percentage = (amount / totalSpent) * 100
		}
		result = append(result, CategorySpending{
			ID:         catID,
			Name:       cat.Name,
			Color:      cat.Color,
			Amount:     amount,
			Percentage: percentage,
		})
	}

	// Sort by amount descending
	sort.Slice(result, func(i, j int) bool {
		return result[i].Amount > result[j].Amount
	})

	return &CategoryBreakdownResponse{
		TotalSpent: totalSpent,
		Period:     Period{Start: startDate, End: endDate},
		Categories: result,
	}, nil
}

func (s *AnalyticsService) GetDailySpending(startDate, endDate string) (*DailySpendingResponse, error) {
	// Get all expenses in date range
	expenses, err := s.expenseRepo.GetByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Aggregate by date
	dailyTotals := make(map[string]float64)
	dailyByCategory := make(map[string]map[int64]float64)

	for _, exp := range expenses {
		// Normalize date to YYYY-MM-DD format (handles both "2006-01-02" and "2006-01-02T15:04:05Z" formats)
		dateKey := exp.Date
		if len(dateKey) > 10 {
			dateKey = dateKey[:10]
		}

		dailyTotals[dateKey] += exp.Amount

		if dailyByCategory[dateKey] == nil {
			dailyByCategory[dateKey] = make(map[int64]float64)
		}
		dailyByCategory[dateKey][exp.CategoryID] += exp.Amount
	}

	// Generate all dates in range
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	var dailySpending []DailySpendingItem
	var totalSpent float64
	var highestDay, lowestDay DayAmount
	highestDay.Amount = -1
	lowestDay.Amount = -1

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		total := dailyTotals[dateStr]
		totalSpent += total

		item := DailySpendingItem{
			Date:  dateStr,
			Total: total,
		}

		// Add category breakdown
		if cats, ok := dailyByCategory[dateStr]; ok {
			for catID, amount := range cats {
				item.ByCategory = append(item.ByCategory, CategoryDailySpending{
					CategoryID: catID,
					Amount:     amount,
				})
			}
		}

		dailySpending = append(dailySpending, item)

		// Track highest and lowest
		if highestDay.Amount < 0 || total > highestDay.Amount {
			highestDay = DayAmount{Date: dateStr, Amount: total}
		}
		if lowestDay.Amount < 0 || total < lowestDay.Amount {
			lowestDay = DayAmount{Date: dateStr, Amount: total}
		}
	}

	days := len(dailySpending)
	avgDaily := 0.0
	if days > 0 {
		avgDaily = totalSpent / float64(days)
	}

	return &DailySpendingResponse{
		Period:        Period{Start: startDate, End: endDate},
		DailySpending: dailySpending,
		AverageDaily:  avgDaily,
		HighestDay:    highestDay,
		LowestDay:     lowestDay,
	}, nil
}

func (s *AnalyticsService) GetSummary(startDate, endDate string) (*SummaryResponse, error) {
	// Get all expenses in date range
	expenses, err := s.expenseRepo.GetByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Get categories
	categories, err := s.categoryRepo.List()
	if err != nil {
		return nil, err
	}

	categoryMap := make(map[int64]expense.Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	// Calculate totals
	var totalSpent float64
	categoryTotals := make(map[int64]float64)

	for _, exp := range expenses {
		totalSpent += exp.Amount
		categoryTotals[exp.CategoryID] += exp.Amount
	}

	// Find top category
	var topCategoryID int64
	var topCategorySpent float64
	for catID, amount := range categoryTotals {
		if amount > topCategorySpent {
			topCategoryID = catID
			topCategorySpent = amount
		}
	}

	topCategoryName := ""
	if cat, ok := categoryMap[topCategoryID]; ok {
		topCategoryName = cat.Name
	}

	// Calculate days
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)
	days := int(end.Sub(start).Hours()/24) + 1
	avgDaily := 0.0
	if days > 0 {
		avgDaily = totalSpent / float64(days)
	}

	return &SummaryResponse{
		Period:           Period{Start: startDate, End: endDate},
		TotalSpent:       totalSpent,
		TransactionCount: len(expenses),
		AverageDaily:     avgDaily,
		TopCategory:      topCategoryName,
		TopCategorySpent: topCategorySpent,
	}, nil
}
