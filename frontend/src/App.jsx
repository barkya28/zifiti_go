import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Layout from './components/Layout'
import Login from './pages/Login'
import Greet from './pages/Greet'

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/" element={<Layout />}>
          <Route index element={<Navigate to="/greet" replace />} />
          <Route path="greet" element={<Greet />} />
        </Route>
        <Route path="*" element={<Navigate to="/greet" replace />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App
