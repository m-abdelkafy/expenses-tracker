import { useState } from 'react';
import { Card } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Progress } from '../../components/ui/Progress';
import { Alert } from '../../components/ui/Alert';
import { useBudgets, useBudgetStatus, useCreateBudget, useDeleteBudget } from '../../hooks/useBudgets';
import { useCategories } from '../../hooks/useCategories';

export function BudgetsPage() {
  const [periodType, setPeriodType] = useState<'monthly' | 'weekly'>('monthly');
  const [showForm, setShowForm] = useState(false);
  const [formData, setFormData] = useState({
    category_id: 0,
    amount: '',
    period_type: 'monthly' as 'monthly' | 'weekly',
  });

  const { data: budgetStatus, isLoading: statusLoading } = useBudgetStatus(periodType);
  const { data: budgets } = useBudgets();
  const { data: categories } = useCategories();
  const createMutation = useCreateBudget();
  const deleteMutation = useDeleteBudget();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formData.category_id || !formData.amount) return;

    await createMutation.mutateAsync({
      category_id: formData.category_id,
      amount: parseFloat(formData.amount),
      period_type: formData.period_type,
    });

    setFormData({ category_id: 0, amount: '', period_type: 'monthly' });
    setShowForm(false);
  };

  const handleDelete = async (id: number) => {
    if (window.confirm('Are you sure you want to delete this budget?')) {
      await deleteMutation.mutateAsync(id);
    }
  };

  // Get categories that don't have a budget for the selected period
  const availableCategories = categories?.filter(
    (cat) =>
      !budgets?.some(
        (b) => b.category_id === cat.id && b.period_type === formData.period_type
      )
  );

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold text-gray-900">Budgets</h2>
        <div className="flex gap-2">
          <Button
            variant={periodType === 'monthly' ? 'primary' : 'secondary'}
            size="sm"
            onClick={() => setPeriodType('monthly')}
          >
            Monthly
          </Button>
          <Button
            variant={periodType === 'weekly' ? 'primary' : 'secondary'}
            size="sm"
            onClick={() => setPeriodType('weekly')}
          >
            Weekly
          </Button>
        </div>
      </div>

      {/* Summary */}
      {budgetStatus && (
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          <Card>
            <div className="text-center">
              <p className="text-sm text-gray-500">Period</p>
              <p className="text-sm font-medium">
                {budgetStatus.period_start} - {budgetStatus.period_end}
              </p>
            </div>
          </Card>
          <Card>
            <div className="text-center">
              <p className="text-sm text-gray-500">Total Budget</p>
              <p className="text-2xl font-bold text-gray-900">
                ${budgetStatus.total_budget.toFixed(2)}
              </p>
            </div>
          </Card>
          <Card>
            <div className="text-center">
              <p className="text-sm text-gray-500">Total Spent</p>
              <p className="text-2xl font-bold text-gray-900">
                ${budgetStatus.total_spent.toFixed(2)}
              </p>
            </div>
          </Card>
          <Card>
            <div className="text-center">
              <p className="text-sm text-gray-500">Days Remaining</p>
              <p className="text-2xl font-bold text-gray-900">
                {budgetStatus.days_remaining}
              </p>
            </div>
          </Card>
        </div>
      )}

      {/* Add Budget Form */}
      <Card title="Add Budget">
        {showForm ? (
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Category
                </label>
                <select
                  className="w-full rounded-md border border-gray-300 px-3 py-2"
                  value={formData.category_id}
                  onChange={(e) =>
                    setFormData({ ...formData, category_id: parseInt(e.target.value) })
                  }
                  required
                >
                  <option value="">Select category...</option>
                  {availableCategories?.map((cat) => (
                    <option key={cat.id} value={cat.id}>
                      {cat.name}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Amount ($)
                </label>
                <input
                  type="number"
                  step="0.01"
                  min="0"
                  className="w-full rounded-md border border-gray-300 px-3 py-2"
                  value={formData.amount}
                  onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
                  required
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Period
                </label>
                <select
                  className="w-full rounded-md border border-gray-300 px-3 py-2"
                  value={formData.period_type}
                  onChange={(e) =>
                    setFormData({
                      ...formData,
                      period_type: e.target.value as 'monthly' | 'weekly',
                    })
                  }
                >
                  <option value="monthly">Monthly</option>
                  <option value="weekly">Weekly</option>
                </select>
              </div>
            </div>
            <div className="flex gap-2">
              <Button type="submit" disabled={createMutation.isPending}>
                {createMutation.isPending ? 'Saving...' : 'Save Budget'}
              </Button>
              <Button type="button" variant="secondary" onClick={() => setShowForm(false)}>
                Cancel
              </Button>
            </div>
          </form>
        ) : (
          <Button onClick={() => setShowForm(true)}>Add New Budget</Button>
        )}
      </Card>

      {/* Budget List */}
      <Card title={`${periodType === 'monthly' ? 'Monthly' : 'Weekly'} Budgets`}>
        {statusLoading ? (
          <div className="text-center py-8">Loading...</div>
        ) : !budgetStatus?.budgets?.length ? (
          <div className="text-center py-8 text-gray-500">
            No budgets set. Add a budget to start tracking!
          </div>
        ) : (
          <div className="space-y-4">
            {budgetStatus.budgets?.map((budget) => (
              <div key={budget.id} className="border rounded-lg p-4">
                <div className="flex justify-between items-start mb-2">
                  <div>
                    <h4 className="font-medium text-gray-900">{budget.category_name}</h4>
                    {budget.alert && (
                      <Alert
                        variant={budget.status === 'danger' ? 'danger' : 'warning'}
                        className="mt-2 text-sm"
                      >
                        {budget.alert}
                      </Alert>
                    )}
                  </div>
                  <Button
                    variant="danger"
                    size="sm"
                    onClick={() => handleDelete(budget.id)}
                  >
                    Delete
                  </Button>
                </div>

                <div className="space-y-2">
                  <div className="flex justify-between text-sm">
                    <span>
                      Spent: ${budget.spent_amount.toFixed(2)} / ${budget.budget_amount.toFixed(2)}
                    </span>
                    <span>Remaining: ${budget.remaining_amount.toFixed(2)}</span>
                  </div>
                  <Progress
                    value={budget.percentage_used}
                    status={budget.status}
                    size="md"
                    showLabel
                  />
                  <div className="flex justify-between text-xs text-gray-500">
                    <span>Daily avg: ${budget.daily_average.toFixed(2)}</span>
                    <span>Projected: ${budget.projected_total.toFixed(2)}</span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}
