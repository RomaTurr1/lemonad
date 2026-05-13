import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { User } from '../types'
import Card from '../components/Card'

export default function Users() {
  const [users, setUsers] = useState<User[]>([])
  const [q, setQ] = useState('')
  const load = () => api<User[]>(`/users?q=${encodeURIComponent(q)}`).then(setUsers)
  useEffect(() => { load() }, [])
  async function add(id:number){ await api(`/friends/request/${id}`, {method:'POST'}); alert('Заявка отправлена') }
  return <Card><h1>Пользователи и друзья</h1><div className="row"><input value={q} onChange={e=>setQ(e.target.value)} placeholder="Поиск пользователей"/><button onClick={load}>Найти</button></div>{users.map(u=><div className="item" key={u.id}><b>{u.first_name} {u.last_name}</b><span>{u.email} · {u.group_name}</span><button onClick={()=>add(u.id)}>Добавить</button></div>)}</Card>
}
