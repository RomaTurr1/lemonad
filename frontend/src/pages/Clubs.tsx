import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { Club } from '../types'
import Card from '../components/Card'

export default function Clubs() {
  const [clubs, setClubs] = useState<Club[]>([])
  useEffect(()=>{ api<Club[]>('/clubs').then(setClubs) }, [])
  async function join(id:number){ await api(`/clubs/${id}/join`, {method:'POST'}); alert('Вы вступили в клуб') }
  return <><h1>Клубы и кружки</h1><div className="cards">{clubs.map(c=><Card key={c.id}><h2>{c.name}</h2><p>{c.description}</p><p><b>Встречи:</b> {c.schedule}</p><p><b>Контакт:</b> {c.contact}</p><button onClick={()=>join(c.id)}>Вступить</button></Card>)}</div></>
}
