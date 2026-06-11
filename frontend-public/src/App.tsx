import { VatChecker } from './features/vat/components/VatChecker'
import { Navigate, Route, Routes } from 'react-router-dom'

function App() {
  return (
    <div className="min-h-screen bg-[#f4f4f6] dark:bg-[#0b0b0f]">
      <Routes>
        <Route path="/" element={<VatChecker />} />
        <Route path="/:vatNumber" element={<VatChecker />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </div>
  )
}

export default App
