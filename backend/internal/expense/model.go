package expense

import "time"

type Category struct {
	ID        int64     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Color     string    `db:"color" json:"color"`
	Icon      *string   `db:"icon" json:"icon,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CreateCategoryRequest struct {
	Name  string `json:"name" validate:"required,min=1,max=50"`
	Color string `json:"color" validate:"required,hexcolor"`
}

type UpdateCategoryRequest struct {
	Name  string `json:"name" validate:"omitempty,min=1,max=50"`
	Color string `json:"color" validate:"omitempty,hexcolor"`
}

type Expense struct {
	ID            int64     `db:"id" json:"id"`
	Date          string    `db:"date" json:"date"`
	Description   string    `db:"description" json:"description"`
	Amount        float64   `db:"amount" json:"amount"`
	CategoryID    int64     `db:"category_id" json:"category_id"`
	CategoryName  string    `db:"category_name" json:"category_name,omitempty"`
	CategoryColor string    `db:"category_color" json:"category_color,omitempty"`
	ImportBatchID *int64    `db:"import_batch_id" json:"import_batch_id,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

type CreateExpenseRequest struct {
	Date        string  `json:"date" validate:"required"`
	Description string  `json:"description" validate:"required,min=1,max=255"`
	Amount      float64 `json:"amount" validate:"required,gt=0"`
	CategoryID  int64   `json:"category_id" validate:"required"`
}

type UpdateExpenseRequest struct {
	Date        string  `json:"date" validate:"omitempty"`
	Description string  `json:"description" validate:"omitempty,min=1,max=255"`
	Amount      float64 `json:"amount" validate:"omitempty,gt=0"`
	CategoryID  int64   `json:"category_id" validate:"omitempty"`
}

type ExpenseFilter struct {
	StartDate  string
	EndDate    string
	CategoryID int64
	Page       int
	Limit      int
}

type ExpenseListResponse struct {
	Expenses   []Expense `json:"expenses"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	TotalPages int       `json:"total_pages"`
}

type ImportBatch struct {
	ID              int64     `db:"id" json:"id"`
	Filename        string    `db:"filename" json:"filename"`
	RecordsImported int       `db:"records_imported" json:"records_imported"`
	RecordsSkipped  int       `db:"records_skipped" json:"records_skipped"`
	ImportedAt      time.Time `db:"imported_at" json:"imported_at"`
}
