import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { AdminApiError, setViesOffline } from '../../api/adminApi'
import { useAuth } from '../auth/useAuth'

export function AdminDashboardPage() {
  const navigate = useNavigate()
  const { adminEmail, clearAuth } = useAuth()
  const [forcedOffline, setForcedOffline] = useState<boolean | null>(null)
  const [statusMessage, setStatusMessage] = useState<string | null>(null)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const updateOffline = async (enabled: boolean) => {
    if (isSubmitting) {
      return
    }

    setIsSubmitting(true)
    setErrorMessage(null)
    setStatusMessage(null)

    try {
      const response = await setViesOffline(enabled)
      setForcedOffline(response.forcedOffline)
      setStatusMessage(response.forcedOffline ? 'Offline mode is enabled.' : 'Offline mode is disabled.')
    } catch (error) {
      if (error instanceof AdminApiError && error.status === 401) {
        clearAuth()
        navigate('/login', { replace: true })
        return
      }

      setErrorMessage(error instanceof Error ? error.message : 'Could not update offline mode.')
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="admin-container">
      <div className="admin-panel admin-form">
        <h1>Admin Debug Controls</h1>
        <p>Signed in as <strong>{adminEmail ?? 'unknown admin'}</strong></p>

        <div className="admin-actions">
          <button
            type="button"
            className="admin-button"
            disabled={isSubmitting}
            onClick={() => void updateOffline(true)}
          >
            {isSubmitting ? 'Updating...' : 'Enable VIES offline mode'}
          </button>

          <button
            type="button"
            className="admin-button admin-button-secondary"
            disabled={isSubmitting}
            onClick={() => void updateOffline(false)}
          >
            {isSubmitting ? 'Updating...' : 'Disable VIES offline mode'}
          </button>
        </div>

        {forcedOffline !== null && (
          <p className="admin-meta">Current forcedOffline state: <strong>{String(forcedOffline)}</strong></p>
        )}
        {statusMessage && <p className="admin-success">{statusMessage}</p>}
        {errorMessage && <p className="admin-error">{errorMessage}</p>}
      </div>
    </div>
  )
}
