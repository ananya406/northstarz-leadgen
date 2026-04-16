import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuthStore } from './store/authStore'
import Layout from './components/layout/Layout'
import LoginPage from './pages/LoginPage'
import LeadsPage from './pages/LeadsPage'
import LeadDetailPage from './pages/LeadDetailPage'
import InboxPage from './pages/InboxPage'
import AnalyticsPage from './pages/AnalyticsPage'
import BookingsPage from './pages/BookingsPage'
import CampaignsPage from './pages/CampaignsPage'
import IntegrationsPage from './pages/IntegrationsPage'
import ReviewPage from './pages/ReviewPage'
import SentEmailsPage from './pages/SentEmailsPage'

function PrivateRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuthStore()
  return isAuthenticated ? <>{children}</> : <Navigate to="/login" replace />
}

export default function App() {
  const { isAuthenticated } = useAuthStore()

  return (
    <Routes>
      <Route
        path="/login"
        element={isAuthenticated ? <Navigate to="/leads" replace /> : <LoginPage />}
      />
      <Route
        path="/"
        element={
          <PrivateRoute>
            <Layout />
          </PrivateRoute>
        }
      >
        <Route index element={<Navigate to="/leads" replace />} />
        <Route path="leads" element={<LeadsPage />} />
        <Route path="leads/:id" element={<LeadDetailPage />} />
        <Route path="inbox" element={<InboxPage />} />
        <Route path="analytics" element={<AnalyticsPage />} />
        <Route path="bookings" element={<BookingsPage />} />
        <Route path="campaigns" element={<CampaignsPage />} />
        <Route path="integrations" element={<IntegrationsPage />} />
        <Route path="review" element={<ReviewPage />} />
        <Route path="sent" element={<SentEmailsPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/leads" replace />} />
    </Routes>
  )
}
