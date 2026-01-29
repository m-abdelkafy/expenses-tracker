import { Card } from '../../components/ui/Card';
import { Alert } from '../../components/ui/Alert';
import { Progress } from '../../components/ui/Progress';
import { CategoryPieChart } from '../../components/charts/CategoryPieChart';
import { DailySpendingChart } from '../../components/charts/DailySpendingChart';
import { useSummary, useCategoryBreakdown, useDailySpending } from '../../hooks/useAnalytics';
import { useBudgetStatus } from '../../hooks/useBudgets';
import { format, startOfMonth } from 'date-fns';

export function Dashboard() {
  const startDate = format(startOfMonth(new Date()), 'yyyy-MM-dd');
  const endDate = format(new Date(), 'yyyy-MM-dd');

  const { data: summary, isLoading: summaryLoading } = useSummary(startDate, endDate);
  const { data: categoryData, isLoading: categoryLoading } = useCategoryBreakdown(startDate, endDate);
  const { data: dailyData, isLoading: dailyLoading } = useDailySpending(startDate, endDate);
  const { data: budgetStatus, isLoading: budgetLoading } = useBudgetStatus('monthly');

  const alertBudgets = budgetStatus?.budgets?.filter(
    (b) => b.status === 'warning' || b.status === 'danger'
  ) || [];

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold text-gray-900">Dashboard</h2>

      {/* Summary Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Total Spent This Month</p>
            <p className="text-3xl font-bold text-gray-900">
              {summaryLoading ? '...' : `$${summary?.total_spent.toFixed(2) || '0.00'}`}
            </p>
          </div>
        </Card>
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Daily Average</p>
            <p className="text-3xl font-bold text-gray-900">
              {summaryLoading ? '...' : `$${summary?.average_daily.toFixed(2) || '0.00'}`}
            </p>
          </div>
        </Card>
        <Card>
          <div className="text-center">
            <p className="text-sm text-gray-500">Top Category</p>
            <p className="text-xl font-bold text-gray-900">
              {summaryLoading ? '...' : summary?.top_category || 'N/A'}
            </p>
            <p className="text-sm text-gray-500">
              {summaryLoading ? '' : `$${summary?.top_category_spent.toFixed(2) || '0.00'}`}
            </p>
          </div>
        </Card>
      </div>

      {/* Budget Alerts */}
      {alertBudgets.length > 0 && (
        <Card title="Budget Alerts">
          <div className="space-y-3">
            {alertBudgets.map((budget) => (
              <Alert
                key={budget.id}
                variant={budget.status === 'danger' ? 'danger' : 'warning'}
              >
                <div className="flex items-center justify-between">
                  <div>
                    <span className="font-medium">{budget.category_name}</span>
                    <span className="ml-2 text-sm">{budget.alert}</span>
                  </div>
                  <div className="text-sm">
                    ${budget.spent_amount.toFixed(2)} / ${budget.budget_amount.toFixed(2)}
                  </div>
                </div>
                <Progress
                  value={budget.percentage_used}
                  status={budget.status}
                  size="sm"
                />
              </Alert>
            ))}
          </div>
        </Card>
      )}

      {/* Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card title="Spending by Category">
          {categoryLoading ? (
            <div className="h-64 flex items-center justify-center">Loading...</div>
          ) : (
            <CategoryPieChart data={categoryData?.categories || []} />
          )}
        </Card>
        <Card title="Daily Spending">
          {dailyLoading ? (
            <div className="h-64 flex items-center justify-center">Loading...</div>
          ) : (
            <DailySpendingChart data={dailyData?.daily_spending || []} />
          )}
        </Card>
      </div>

      {/* Budget Progress */}
      {!budgetLoading && budgetStatus?.budgets && budgetStatus.budgets.length > 0 && (
        <Card title="Monthly Budget Progress">
          <div className="space-y-4">
            {budgetStatus.budgets.map((budget) => (
              <div key={budget.id}>
                <div className="flex justify-between text-sm mb-1">
                  <span className="font-medium">{budget.category_name}</span>
                  <span>
                    ${budget.spent_amount.toFixed(2)} / ${budget.budget_amount.toFixed(2)}
                  </span>
                </div>
                <Progress
                  value={budget.percentage_used}
                  status={budget.status}
                  showLabel
                />
              </div>
            ))}
          </div>
        </Card>
      )}
    </div>
  );
}
