import { useState, useCallback } from 'react';
import { useDropzone } from 'react-dropzone';
import { format } from 'date-fns';
import { Card } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Alert } from '../../components/ui/Alert';
import { useExpenses, useImportExpenses, useDeleteExpense } from '../../hooks/useExpenses';
import { useCategories } from '../../hooks/useCategories';
import type { ImportResult } from '../../types';

export function ExpensesPage() {
  const [page, setPage] = useState(1);
  const [importResult, setImportResult] = useState<ImportResult | null>(null);
  const { data: expensesData, isLoading } = useExpenses({ page, limit: 20 });
  const { data: _categories } = useCategories();
  const importMutation = useImportExpenses();
  const deleteMutation = useDeleteExpense();

  const onDrop = useCallback(
    async (acceptedFiles: File[]) => {
      if (acceptedFiles.length === 0) return;
      const file = acceptedFiles[0];
      try {
        const result = await importMutation.mutateAsync(file);
        setImportResult(result);
      } catch (error) {
        console.error('Import failed:', error);
      }
    },
    [importMutation]
  );

  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    onDrop,
    accept: { 'text/csv': ['.csv'] },
    multiple: false,
  });

  const handleDelete = async (id: number) => {
    if (window.confirm('Are you sure you want to delete this expense?')) {
      await deleteMutation.mutateAsync(id);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h2 className="text-2xl font-bold text-gray-900">Expenses</h2>
      </div>

      {/* CSV Upload */}
      <Card title="Import CSV">
        <div
          {...getRootProps()}
          className={`border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-colors ${
            isDragActive
              ? 'border-primary-500 bg-primary-50'
              : 'border-gray-300 hover:border-gray-400'
          }`}
        >
          <input {...getInputProps()} />
          {importMutation.isPending ? (
            <p className="text-gray-600">Importing...</p>
          ) : isDragActive ? (
            <p className="text-primary-600">Drop the CSV file here...</p>
          ) : (
            <div>
              <p className="text-gray-600">
                Drag & drop a CSV file here, or click to select
              </p>
              <p className="text-sm text-gray-400 mt-2">
                Expected columns: Date, Description, Amount, Category
              </p>
            </div>
          )}
        </div>

        {importResult && (
          <div className="mt-4">
            <Alert variant={importResult.records_skipped > 0 ? 'warning' : 'success'}>
              <p>
                Imported {importResult.records_imported} records
                {importResult.records_skipped > 0 &&
                  `, skipped ${importResult.records_skipped}`}
              </p>
              {importResult.errors && importResult.errors.length > 0 && (
                <ul className="mt-2 text-sm">
                  {importResult.errors.slice(0, 5).map((err, i) => (
                    <li key={i}>
                      Row {err.row}: {err.error}
                    </li>
                  ))}
                  {importResult.errors.length > 5 && (
                    <li>...and {importResult.errors.length - 5} more errors</li>
                  )}
                </ul>
              )}
            </Alert>
          </div>
        )}
      </Card>

      {/* Expenses List */}
      <Card title="Recent Expenses">
        {isLoading ? (
          <div className="text-center py-8">Loading...</div>
        ) : !expensesData?.expenses?.length ? (
          <div className="text-center py-8 text-gray-500">
            No expenses yet. Import a CSV to get started!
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
                    <th className="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">
                      Actions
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
                      <td className="px-4 py-3 text-sm text-right">
                        <Button
                          variant="danger"
                          size="sm"
                          onClick={() => handleDelete(expense.id)}
                        >
                          Delete
                        </Button>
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
