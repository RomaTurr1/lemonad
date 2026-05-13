import React, { createContext, useContext, useEffect, useState } from 'react'
import { api } from '../api/client'
import { User } from '../types'

type AuthContextType = {
  user: User | null
  login: (email: string, password: string) => Promise<void>
  register: (data: { email: string; password: string; firstName: string; lastName: string }) => Promise<void>
  logout: () => void
  reload: () => Promise<void>
}

const AuthContext = createContext<AuthContextType | null>(null)
export const useAuth = () => useContext(AuthContext)!

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null)

  const reload = async () => {
    if (!localStorage.getItem('token')) return
    const me = await api<User>('/me')
    setUser(me)
  }

  useEffect(() => { reload().catch(() => logout()) }, [])

  const login = async (email: string, password: string) => {
    const data = await api<{ token: string; user: User }>('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) })
    localStorage.setItem('token', data.token)
    setUser(data.user)
  }

  const register = async (payload: { email: string; password: string; firstName: string; lastName: string }) => {
    const data = await api<{ token: string; user: User }>('/auth/register', { method: 'POST', body: JSON.stringify(payload) })
    localStorage.setItem('token', data.token)
    setUser(data.user)
  }

  const logout = () => { localStorage.removeItem('token'); setUser(null) }

  return <AuthContext.Provider value={{ user, login, register, logout, reload }}>{children}</AuthContext.Provider>
}
