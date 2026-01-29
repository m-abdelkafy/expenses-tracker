# Expenses Tracker

A personal expenses tracker web application with CSV import, analytics dashboard, and budget management.

## Features

- **CSV Import**: Upload CSV files exported from Google Drive with columns: Date, Description, Amount, Category
- **Analytics Dashboard**:
  - Spending by category (pie chart)
  - Daily spending trends (area chart)
  - Summary statistics
- **Budget Management**:
  - Set monthly and weekly budgets per category
  - Visual progress indicators
  - Smart alerts when projected to exceed budget

## Tech Stack

- **Frontend**: React + TypeScript + Vite + Tailwind CSS + Recharts
- **Backend**: Go + Chi router
- **Database**: SQLite

## Getting Started

### Using Docker (Recommended)

```bash
# Start all services
docker-compose up --build

# Or for development with hot reload
docker-compose --profile dev up
```

The app will be available at:
- Frontend: http://localhost:5173
- Backend API: http://localhost:8080

### Manual Setup

#### Backend

```bash
cd backend
go mod download
go run ./cmd/server
```

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

## CSV Format

The expected CSV format is:

```csv
Date,Description,Amount,Category
2026-01-15,Grocery shopping,45.50,Food & Dining
2026-01-16,Uber ride,12.00,Transportation
```

Supported date formats:
- `YYYY-MM-DD` (ISO)
- `MM/DD/YYYY` (US)
- `DD/MM/YYYY` (EU)

## API Endpoints

### Expenses
- `GET /api/v1/expenses` - List expenses with filters
- `POST /api/v1/expenses` - Create expense
- `POST /api/v1/expenses/import` - Import CSV file

### Categories
- `GET /api/v1/categories` - List categories
- `POST /api/v1/categories` - Create category

### Budgets
- `GET /api/v1/budgets` - List budgets
- `POST /api/v1/budgets` - Create/update budget
- `GET /api/v1/budgets/status` - Get budget status with projections

### Analytics
- `GET /api/v1/analytics/summary` - Overall summary
- `GET /api/v1/analytics/by-category` - Spending by category
- `GET /api/v1/analytics/daily` - Daily spending

## Default Categories

- Food & Dining
- Transportation
- Shopping
- Entertainment
- Bills & Utilities
- Healthcare
- Travel
- Other
