import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import Card from '../components/Card'

export default function Login() {
  const { login, register } = useAuth()
  const nav = useNavigate()
  const [isRegister, setIsRegister] = useState(false)
  const [email, setEmail] = useState('student@itstep.kz')
  const [password, setPassword] = useState('student123')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [error, setError] = useState('')

  async function submit(e: React.FormEvent) {
    e.preventDefault(); setError('')
    try {
      if (isRegister) await register({ email, password, firstName, lastName })
      else await login(email, password)
      nav('/feed')
    } catch (err) { setError((err as Error).message) }
  }

  return <Card>
    <h1>{isRegister ? 'Регистрация' : 'Вход'}</h1>
    <p className="muted">Тест: student@itstep.kz / student123 или admin@itstep.kz / admin123</p>
    <form onSubmit={submit} className="form">
      {isRegister && <><input placeholder="Имя" value={firstName} onChange={e=>setFirstName(e.target.value)} /><input placeholder="Фамилия" value={lastName} onChange={e=>setLastName(e.target.value)} /></>}
      <input placeholder="Email" value={email} onChange={e=>setEmail(e.target.value)} />
      <input placeholder="Пароль" type="password" value={password} onChange={e=>setPassword(e.target.value)} />
      {error && <p className="error">{error}</p>}
      <button>{isRegister ? 'Создать аккаунт' : 'Войти'}</button>
    </form>
    <button className="ghost" onClick={()=>setIsRegister(!isRegister)}>{isRegister ? 'Уже есть аккаунт' : 'Создать аккаунт'}</button>
  </Card>
}
