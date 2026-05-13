import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { ReactElement } from 'react'
import Layout from './components/Layout'
import Login from './pages/Login'
import Feed from './pages/Feed'
import Profile from './pages/Profile'
import Users from './pages/Users'
import Clubs from './pages/Clubs'
import News from './pages/News'
import Navigation from './pages/Navigation'
import Search from './pages/Search'
import Admin from './pages/Admin'
import { useAuth } from './context/AuthContext'

function Private({ children }: { children: ReactElement }) {
  const { user } = useAuth()
  return user ? children : <Navigate to="/login" />
}

export default function App() {
  return <BrowserRouter><Layout><Routes>
    <Route path="/" element={<Navigate to="/feed" />} />
    <Route path="/login" element={<Login />} />
    <Route path="/feed" element={<Feed />} />
    <Route path="/profile" element={<Private><Profile /></Private>} />
    <Route path="/users" element={<Private><Users /></Private>} />
    <Route path="/clubs" element={<Clubs />} />
    <Route path="/news" element={<News />} />
    <Route path="/navigation" element={<Navigation />} />
    <Route path="/search" element={<Search />} />
    <Route path="/admin" element={<Private><Admin /></Private>} />
  </Routes></Layout></BrowserRouter>
}
