import { useState } from 'react'
import { api } from '../api/client'
import Card from '../components/Card'

export default function Search() {
  const [q, setQ] = useState('')
  const [res, setRes] = useState<any>(null)
  async function run(){ setRes(await api(`/search?q=${encodeURIComponent(q)}`)) }
  return <Card><h1>Глобальный поиск</h1><div className="row"><input value={q} onChange={e=>setQ(e.target.value)} placeholder="пользователи, посты, клубы, новости"/><button onClick={run}>Искать</button></div>{res && <pre>{JSON.stringify(res, null, 2)}</pre>}</Card>
}
