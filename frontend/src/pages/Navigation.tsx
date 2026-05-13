import { useEffect, useState } from 'react'
import { api } from '../api/client'
import Card from '../components/Card'

export default function Navigation() {
  const [data, setData] = useState<Record<string,string>>({})
  useEffect(()=>{ api<Record<string,string>>('/navigation').then(setData) }, [])
  return <Card><h1>Навигация для студентов</h1>{Object.entries(data).map(([k,v])=><p key={k}><b>{k}:</b> {v}</p>)}</Card>
}
