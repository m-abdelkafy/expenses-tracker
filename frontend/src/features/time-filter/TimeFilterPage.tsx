import { useState, useMemo } from 'react';
import {
  format,
  startOfDay,
  endOfDay,
  startOfMonth,
  endOfMonth,
  startOfYear,
  endOfYear,
  addDays,
  subDays,
  addMonths,
  subMonths,
  addYears,
  subYears,
} from 'date-fns';
import { Card } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { useExpenses } from '../../hooks/useExpenses';
import { useSummary } from '../../hooks/useAnalytics';

type PeriodType = 'daily' | 'monthly' | 'yearly';

function getPeriodRange(date: Date, periodType: PeriodType) {
  switch (periodType) {
    case 'daily':
      return {
        start: format(startOfDay(date), 'yyyy-MM-dd'),
        end: format(endOfDay(date), 'yyyy-MM-dd'),
      };
    case 'monthly':
      return {
        start: format(startOfMonth(date), 'yyyy-MM-dd'),
        end: format(endOfMonth(date), 'yyyy-MM-dd'),
      };
    case 'yearly':
      return {
        start: format(startOfYear(date), 'yyyy-MM-dd'),
        end: format(endOfYear(date), 'yyyy-MM-dd'),
      };
  }
}

function getPeriodLabel(date: Date, periodType: PeriodType): string {
  switch (periodType) {
    case 'daily':
      return format(date, 'EEEE, MMMM d, yyyy');
    case 'monthly':
      return format(date, 'MMMM yyyy');
    case 'yearly':
      return format(date, 'yyyy');
  }
}

function navigatePeriod(date: Date, periodType: PeriodType, direction: 'prev' | 'next'): Date {
  const delta = direction === 'next' ? 1 : -1;
  switch (periodType) {
    case 'daily':
      return delta > 0 ? addDays(date, 1) : subDays(date, 1);
    case 'monthly':
      return delta > 0 ? addMonths(date, 1) : subMonths(date, 1);
    case 'yearly':
      return delta > 0 ? addYears(date, 1) : subYears(date, 1);
  }
}

function getInputType(periodType: PeriodType): string {
  switch (periodType) {
    case 'daily':
      return 'date';
    case 'monthly':
      return 'month';
    case 'yearly':
      return 'number';
  }
}

function getInputValue(date: Date, periodType: PeriodType): string {
  switch (periodType) {
    case 'daily':
      return format(date, 'yyyy-MM-dd');
    case 'monthly':
      return format(date, 'yyyy-MM');
    case 'yearly':
      return format(date, 'yyyy');
  }
}

function parseInputValue(value: string, periodType: PeriodType): Date | null {
  switch (periodType) {
    case 'daily': {
      const d = new Date(value + 'T00:00:00');
      return isNaN(d.getTime()) ? null : d;
    }
    case 'monthly': {
      const d = new Date(value + '-01T00:00:00');
      return isNaN(d.getTime()) ? null : d;
    }
    case 'yearly': {
      const year = parseInt(value, 10);
      if (isNaN(year) || year < 1900 || year > 2100) return null;
      return new Date(year, 0, 1);
    }
  }
}

export function TimeFilterPage() {
  const [periodType, setPeriodType] = useState<PeriodType>('monthly');
  const [selectedDate, setSelectedDate] = useState<Date>(new Date());
  const [page, setPage] = useState(1);

  const { start, end } = useMemo(
    () => getPeriodRange(selectedDate, periodType),
    [selectedDate, periodType]
  );

  const { data: expensesData, isLoading: expensesLoading } = useExpenses({
    start_date: start,
    end_date: end,
    page,
    limit: 20,
  });

  const { data: summary, isLoading: summaryLoading } = useSummary(start, end);

  const handlePeriodChange = (newPeriod: PeriodType) => {
    setPeriodType(newPeriod);
    setPage(1);
  };

  const handleNavigate = (direction: 'prev' | 'next') => {
    setSelectedDate((d) => navigatePeriod(d, periodType, direction));
    setPage(1);
  };

  const handleDateInput = (value: string) => {
    const parsed = parseInputValue(value, periodType);
    if (parsed) {
      setSelectedDate(parsed);
      setPage(1);
    }
  };

  const handleToday = () => {
    setSelectedDate(new Date());
    setPage(1);
  };

  const isCurrentPeriod = useMemo(() => {
    const now = new Date();
    const currentRange = getPeriodRange(now, periodType);
    return start === currentRange.start && end === currentRange.end;
  }, [start, end, periodType]);

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <h2 className="text-2xl font-bold text-gray-900">Expenses by Period</h2>
        <div className="flex gap-1 bg-gray-100 p-1 rounded-lg">
          {(['daily', 'monthly', 'yearly'] as PeriodType[]).map((type) => (
            <button
              key={type}
              onClick={() => handlePeriodChange(type)}
              className={`px-4 py-1.5 text-sm font-medium rounded-md transition-colors ${
                periodType === type
                  ? 'bg-white text-primary-700 shadow-sm'
                  : 'text-gray-600 hover:text-gray-900'
              }`}
            >
              {type.charAt(0).toUpperCase() + type.slice(1)}
            </button>
          ))}
        </div>
      </div>

      {/* Period Navigation */}
      <Card>
        <div className="flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <Button variant="secondary" size="sm" onClick={() => handleNavigate('prev')}>
              &larr; Prev
            </Button>
            <span className="text-lg font-semibold text-gray-900 min-w-[220px] text-center">
              {getPeriodLabel(selectedDate, periodType)}
            </span>
            <Button variant="secondary" size="sm" onClick={() => handleNavigate('next')}>
              Next &rarr;
            </Button>
          </div>
          <div className="flex items-center gap-2">
            {periodType === 'yearly' ? (
              <input
                type="number"
                value={getInputValue(selectedDate, periodType)}
                onChange={(e) => handleDateInput(e.target.value)}
                min="1900"
                max="2100"
                className="border border-gray-300 rounded-lg px-3 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 w-24"
              />
            ) : (
              <input
                type={getInputType(periodType)}
                value={getInputValue(selectedDate, periodType)}
                onChange={(e) => handleDateInput(e.target.value)}
                className="border border-gray-300 rounded-lg px-3 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
              />
            )}
            {!isCurrentPeriod && (
              <Button variant="secondary" size="sm" onClick={handleToday}>
                Today
              </Button>
            )}
          </div>
        </div>
      </Card>

      {/* Summary Stats */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Total Spent</p>
            <p className="text-2xl font-bold text-gray-900">
              {summaryLoading ? '...' : `$${summary?.total_spent.toFixed(2) || '0.00'}`}
            </p>
          </div>
        </Card>
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Transactions</p>
            <p className="text-2xl font-bold text-gray-900">
              {summaryLoading ? '...' : summary?.transaction_count || 0}
            </p>
          </div>
        </Card>
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Daily Average</p>
            <p className="text-2xl font-bold text-gray-900">
              {summaryLoading ? '...' : `$${summary?.average_daily.toFixed(2) || '0.00'}`}
            </p>
          </div>
        </Card>
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Top Category</p>
            <p className="text-lg font-bold text-gray-900">
              {summaryLoading ? '...' : summary?.top_category || 'N/A'}
            </p>
          </div>
        </Card>
      </div>

      {/* Expenses Table */}
      <Card title={`Expenses — ${getPeriodLabel(selectedDate, periodType)}`}>
        {expensesLoading ? (
          <div className="text-center py-8">Loading...</div>
        ) : !expensesData?.expenses?.length ? (
          <div className="text-center py-8 text-gray-500">
            No expenses found for this period.
          </div>
        ) : (
          <>
            <div className="overflow-x-auto">
              <table className="min-w-full divide-y divide-gray-200">
                <thead>
                  <tr>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Date
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Description
                    </th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                      Category
                    </th>
                    <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">
                      Amount
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  {expensesData.expenses.map((expense) => (
                    <tr key={expense.id} className="hover:bg-gray-50">
                      <td className="px-4 py-3 text-sm text-gray-900">
                        {format(new Date(expense.date), 'MMM d, yyyy')}
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-900">
                        {expense.description}
                      </td>
                      <td className="px-4 py-3 text-sm">
                        <span
                          className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium"
                          style={{
                            backgroundColor: `${expense.category_color}20`,
                            color: expense.category_color,
                          }}
                        >
                          {expense.category_name}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-sm text-gray-900 text-right">
                        ${expense.amount.toFixed(2)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Pagination */}
            {expensesData.total_pages > 1 && (
              <div className="flex justify-center gap-2 mt-4">
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                  disabled={page === 1}
                >
                  Previous
                </Button>
                <span className="px-4 py-2 text-sm">
                  Page {page} of {expensesData.total_pages}
                </span>
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => setPage((p) => Math.min(expensesData.total_pages, p + 1))}
                  disabled={page === expensesData.total_pages}
                >
                  Next
                </Button>
              </div>
            )}
          </>
        )}
      </Card>
    </div>
  );
}
