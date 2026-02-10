import { Routes, Route } from 'react-router-dom';
import { Layout } from './components/layout/Layout';
import { Dashboard } from './features/dashboard/Dashboard';
import { ExpensesPage } from './features/expenses/ExpensesPage';
import { AnalyticsPage } from './features/analytics/AnalyticsPage';
import { BudgetsPage } from './features/budgets/BudgetsPage';
import { TimeFilterPage } from './features/time-filter/TimeFilterPage';

function App() {
  return (
    <Routes>
      <Route path="/" element={<Layout />}>
        <Route index element={<Dashboard />} />
        <Route path="expenses" element={<ExpensesPage />} />
        <Route path="time-filter" element={<TimeFilterPage />} />
        <Route path="analytics" element={<AnalyticsPage />} />
        <Route path="budgets" element={<BudgetsPage />} />
      </Route>
    </Routes>
  );
}

export default App;
