package csvimport

import (
	"encoding/json"
	"net/http"
	"strings"

	"expenses-tracker/internal/expense"
)

type CSVService struct {
	expenseRepo  *expense.ExpenseRepository
	categoryRepo *expense.CategoryRepository
	parser       *Parser
}

func NewCSVService(expenseRepo *expense.ExpenseRepository, categoryRepo *expense.CategoryRepository) *CSVService {
	return &CSVService{
		expenseRepo:  expenseRepo,
		categoryRepo: categoryRepo,
		parser:       NewParser(),
	}
}

type ImportResult struct {
	Success         bool         `json:"success"`
	BatchID         int64        `json:"batch_id"`
	RecordsImported int          `json:"records_imported"`
	RecordsSkipped  int          `json:"records_skipped"`
	Errors          []ParseError `json:"errors,omitempty"`
}

func (s *CSVService) Import(filename string, file interface{ Read([]byte) (int, error) }) (*ImportResult, error) {
	// Parse CSV
	parseResult, err := s.parser.Parse(file)
	if err != nil {
		return nil, err
	}

	// Get all categories for matching
	categories, err := s.categoryRepo.List()
	if err != nil {
		return nil, err
	}

	categoryMap := make(map[string]int64)
	for _, cat := range categories {
		categoryMap[strings.ToLower(cat.Name)] = cat.ID
	}

	// Create import batch
	batchID, err := s.expenseRepo.CreateImportBatch(filename)
	if err != nil {
		return nil, err
	}

	// Process valid rows
	var expenses []expense.CreateExpenseRequest
	var errors []ParseError

	// Track created categories to avoid duplicates
	createdCategories := make(map[string]int64)

	for i, row := range parseResult.ValidRows {
		catID, ok := categoryMap[strings.ToLower(row.Category)]
		if !ok {
			// Try to find a close match using aliases
			catID = s.findClosestCategory(row.Category, categoryMap)
		}

		// If still no match, create a new category
		if catID == 0 {
			catNameLower := strings.ToLower(row.Category)

			// Check if we already created this category in this import
			if existingID, exists := createdCategories[catNameLower]; exists {
				catID = existingID
			} else {
				// Create new category
				newCat, err := s.categoryRepo.Create(&expense.CreateCategoryRequest{
					Name:  row.Category,
					Color: s.generateCategoryColor(row.Category),
				})
				if err != nil {
					errors = append(errors, ParseError{
						Row:     i + 2,
						Message: "Failed to create category: " + row.Category,
					})
					continue
				}
				catID = newCat.ID
				categoryMap[catNameLower] = catID
				createdCategories[catNameLower] = catID
			}
		}

		expenses = append(expenses, expense.CreateExpenseRequest{
			Date:        row.Date,
			Description: row.Description,
			Amount:      row.Amount,
			CategoryID:  catID,
		})
	}

	// Batch insert expenses
	if len(expenses) > 0 {
		if err := s.expenseRepo.CreateBatch(expenses, batchID); err != nil {
			return nil, err
		}
	}

	// Combine parse errors with category errors
	allErrors := append(parseResult.Errors, errors...)

	// Update batch with results
	s.expenseRepo.UpdateImportBatch(batchID, len(expenses), len(allErrors))

	return &ImportResult{
		Success:         true,
		BatchID:         batchID,
		RecordsImported: len(expenses),
		RecordsSkipped:  len(allErrors),
		Errors:          allErrors,
	}, nil
}

func (s *CSVService) findClosestCategory(name string, categoryMap map[string]int64) int64 {
	nameLower := strings.ToLower(name)

	// Try exact substring match
	for catName, catID := range categoryMap {
		if strings.Contains(catName, nameLower) || strings.Contains(nameLower, catName) {
			return catID
		}
	}

	// Common aliases - map various names to default categories
	aliases := map[string]string{
		// Food & Dining
		"food":        "food & dining",
		"dining":      "food & dining",
		"restaurant":  "food & dining",
		"groceries":   "food & dining",
		"grocery":     "food & dining",
		"supermarket": "food & dining",
		"coffee":      "food & dining",
		"coffe":       "food & dining",
		"cafe":        "food & dining",
		"lunch":       "food & dining",
		"dinner":      "food & dining",
		"breakfast":   "food & dining",
		// Transportation
		"transport":      "transportation",
		"uber":           "transportation",
		"lyft":           "transportation",
		"gas":            "transportation",
		"fuel":           "transportation",
		"car":            "transportation",
		"mobility":       "transportation",
		"parking":        "transportation",
		"taxi":           "transportation",
		"metro":          "transportation",
		"bus":            "transportation",
		// Shopping
		"shop":     "shopping",
		"amazon":   "shopping",
		"retail":   "shopping",
		"clothes":  "shopping",
		"clothing": "shopping",
		// Entertainment
		"entertainment": "entertainment",
		"movies":        "entertainment",
		"netflix":       "entertainment",
		"spotify":       "entertainment",
		"games":         "entertainment",
		"free time":     "entertainment",
		// Bills & Utilities
		"bills":         "bills & utilities",
		"utilities":     "bills & utilities",
		"electricity":   "bills & utilities",
		"water":         "bills & utilities",
		"internet":      "bills & utilities",
		"subscriptions": "bills & utilities",
		"subscription":  "bills & utilities",
		"phone":         "bills & utilities",
		"mobile":        "bills & utilities",
		// Healthcare
		"health":   "healthcare",
		"medical":  "healthcare",
		"doctor":   "healthcare",
		"pharmacy": "healthcare",
		"medicine": "healthcare",
		// Travel
		"vacation": "travel",
		"hotel":    "travel",
		"flight":   "travel",
		"trip":     "travel",
		// Other
		"misc":          "other",
		"miscellaneous": "other",
		"gifts":         "other",
		"gift":          "other",
	}

	if alias, ok := aliases[nameLower]; ok {
		if catID, ok := categoryMap[alias]; ok {
			return catID
		}
	}

	return 0
}

// generateCategoryColor generates a consistent color for a category name
func (s *CSVService) generateCategoryColor(name string) string {
	colors := []string{
		"#EF4444", "#F59E0B", "#10B981", "#3B82F6",
		"#8B5CF6", "#EC4899", "#06B6D4", "#84CC16",
		"#F97316", "#14B8A6", "#6366F1", "#A855F7",
	}

	// Simple hash based on name
	hash := 0
	for _, c := range strings.ToLower(name) {
		hash = hash*31 + int(c)
	}
	if hash < 0 {
		hash = -hash
	}

	return colors[hash%len(colors)]
}

// CSVHandler
type CSVHandler struct {
	service *CSVService
}

func NewCSVHandler(service *CSVService) *CSVHandler {
	return &CSVHandler{service: service}
}

func (h *CSVHandler) Import(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to get file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file extension
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".csv") {
		http.Error(w, "File must be a CSV", http.StatusBadRequest)
		return
	}

	result, err := h.service.Import(header.Filename, file)
	if err != nil {
		http.Error(w, "Import failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
