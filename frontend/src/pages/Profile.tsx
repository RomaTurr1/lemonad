import { useState } from 'react'
import { User } from '../types'
import { useAuth } from '../context/AuthContext'
import { api } from '../api/client'
import Card from '../components/Card'

export default function Profile() {
  const { user, reload } = useAuth()
  const [form, setForm] = useState(user || null)
  if (!user || !form) return <Card>Нужно войти</Card>
  const set = (k: keyof User, v: string) => setForm({ ...form, [k]: v })
  async function save() { await api('/me', { method:'PUT', body: JSON.stringify(form) }); reload() }
  return <Card>
    <h1>Профиль</h1>
    <div className="grid2">
      <input placeholder="Имя" value={form.first_name || ''} onChange={e=>set('first_name', e.target.value)} />
      <input placeholder="Фамилия" value={form.last_name || ''} onChange={e=>set('last_name', e.target.value)} />
      <input placeholder="Группа" value={form.group_name || ''} onChange={e=>set('group_name', e.target.value)} />
      <input placeholder="Курс" value={form.course || ''} onChange={e=>set('course', e.target.value)} />
      <input placeholder="Направление" value={form.direction || ''} onChange={e=>set('direction', e.target.value)} />
      <input placeholder="Аватар URL" value={form.avatar_url || ''} onChange={e=>set('avatar_url', e.target.value)} />
    </div>
    <textarea placeholder="О себе" value={form.bio || ''} onChange={e=>set('bio', e.target.value)} />
    <input placeholder="Клубы / интересы через запятую" value={form.interests || ''} onChange={e=>set('interests', e.target.value)} />
    <button onClick={save}>Сохранить</button>
  </Card>
}
