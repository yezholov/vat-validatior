import { Navigate, Route, Routes } from 'react-router-dom'
import { AdminAppShell } from './features/admin-shell/layout/AdminAppShell'
import { CompaniesPage } from './features/admin-shell/pages/CompaniesPage'
import { CompanyDetailPage } from './features/admin-shell/pages/CompanyDetailPage'
import { OverviewPage } from './features/admin-shell/pages/OverviewPage'
import { RequestsPage } from './features/admin-shell/pages/RequestsPage'
import { AdminLoginPage } from './features/auth/AdminLoginPage'
import { ProtectedAdminRoute } from './router/ProtectedAdminRoute'

function App() {
  return (
    <Routes>
      <Route path="/login" element={<AdminLoginPage />} />
      <Route
        path="/"
        element={(
          <ProtectedAdminRoute>
            <AdminAppShell />
          </ProtectedAdminRoute>
        )}
      >
        <Route index element={<Navigate to="/overview" replace />} />
        <Route path="overview" element={<OverviewPage />} />
        <Route path="requests" element={<RequestsPage />} />
        <Route path="companies" element={<CompaniesPage />} />
        <Route path="companies/:vat" element={<CompanyDetailPage />} />
        <Route path="*" element={<Navigate to="/overview" replace />} />
      </Route>
      <Route path="*" element={<Navigate to="/login" replace />} />
    </Routes>
  )
}

export default App
