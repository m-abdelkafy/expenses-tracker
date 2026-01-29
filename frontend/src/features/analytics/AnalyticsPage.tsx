import { useState } from 'react';
import { format, subDays, startOfMonth, endOfMonth, subMonths } from 'date-fns';
import { Card } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { CategoryPieChart } from '../../components/charts/CategoryPieChart';
import { DailySpendingChart } from '../../components/charts/DailySpendingChart';
import { useSummary, useCategoryBreakdown, useDailySpending } from '../../hooks/useAnalytics';

type DateRange = 'week' | 'month' | 'last-month' | 'custom';

export function AnalyticsPage() {
  const [dateRange, setDateRange] = useState<DateRange>('month');

  const getDateRange = () => {
    const now = new Date();
    switch (dateRange) {
      case 'week':
        return {
          start: format(subDays(now, 7), 'yyyy-MM-dd'),
          end: format(now, 'yyyy-MM-dd'),
        };
      case 'month':
        return {
          start: format(startOfMonth(now), 'yyyy-MM-dd'),
          end: format(now, 'yyyy-MM-dd'),
        };
      case 'last-month':
        const lastMonth = subMonths(now, 1);
        return {
          start: format(startOfMonth(lastMonth), 'yyyy-MM-dd'),
          end: format(endOfMonth(lastMonth), 'yyyy-MM-dd'),
        };
      default:
        return {
          start: format(startOfMonth(now), 'yyyy-MM-dd'),
          end: format(now, 'yyyy-MM-dd'),
        };
    }
  };

  const { start, end } = getDateRange();

  const { data: summary, isLoading: summaryLoading } = useSummary(start, end);
  const { data: categoryData, isLoading: categoryLoading } = useCategoryBreakdown(start, end);
  const { data: dailyData, isLoading: dailyLoading } = useDailySpending(start, end);

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold text-gray-900">Analytics</h2>
        <div className="flex gap-2">
          {(['week', 'month', 'last-month'] as DateRange[]).map((range) => (
            <Button
              key={range}
              variant={dateRange === range ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => setDateRange(range)}
            >
              {range === 'week' && 'Last 7 Days'}
              {range === 'month' && 'This Month'}
              {range === 'last-month' && 'Last Month'}
            </Button>
          ))}
        </div>
      </div>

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

      {/* Category Breakdown */}
      <Card title="Spending by Category">
        {categoryLoading ? (
          <div className="h-64 flex items-center justify-center">Loading...</div>
        ) : (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <CategoryPieChart data={categoryData?.categories || []} />
            <div className="space-y-2">
              {categoryData?.categories?.map((cat) => (
                <div
                  key={cat.id}
                  className="flex items-center justify-between p-2 rounded hover:bg-gray-50"
                >
                  <div className="flex items-center gap-2">
                    <div
                      className="w-3 h-3 rounded-full"
                      style={{ backgroundColor: cat.color }}
                    />
                    <span className="text-sm font-medium">{cat.name}</span>
                  </div>
                  <div className="text-right">
                    <span className="text-sm font-medium">${cat.amount.toFixed(2)}</span>
                    <span className="text-xs text-gray-500 ml-2">
                      ({cat.percentage.toFixed(1)}%)
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </Card>

      {/* Daily Spending */}
      <Card title="Daily Spending Trend">
        {dailyLoading ? (
          <div className="h-64 flex items-center justify-center">Loading...</div>
        ) : (
          <>
            <DailySpendingChart data={dailyData?.daily_spending || []} />
            <div className="mt-4 grid grid-cols-3 gap-4 text-center">
              <div>
                <p className="text-sm text-gray-500">Average</p>
                <p className="text-lg font-medium">
                  ${dailyData?.average_daily.toFixed(2) || '0.00'}
                </p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Highest Day</p>
                <p className="text-lg font-medium">
                  ${dailyData?.highest_day.amount.toFixed(2) || '0.00'}
                </p>
                <p className="text-xs text-gray-400">
                  {dailyData?.highest_day.date
                    ? format(new Date(dailyData.highest_day.date), 'MMM d')
                    : ''}
                </p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Lowest Day</p>
                <p className="text-lg font-medium">
                  ${dailyData?.lowest_day.amount.toFixed(2) || '0.00'}
                </p>
                <p className="text-xs text-gray-400">
                  {dailyData?.lowest_day.date
                    ? format(new Date(dailyData.lowest_day.date), 'MMM d')
                    : ''}
                </p>
              </div>
            </div>
          </>
        )}
      </Card>
    </div>
  );
}
