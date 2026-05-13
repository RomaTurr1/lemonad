import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { Club, News, User } from '../types'
import Card from '../components/Card'

export default function Admin() {
  const [users, setUsers] = useState<User[]>([])
  const [club, setClub] = useState({ name:'', description:'', schedule:'', contact:'' })
  const [news, setNews] = useState({ title:'', content:'', type:'news' })
  const load = () => api<User[]>('/admin/users').then(setUsers)
  useEffect(()=>{ load() }, [])
  async function createClub(){ await api<Club>('/admin/clubs',{method:'POST', body:JSON.stringify(club)}); setClub({name:'',description:'',schedule:'',contact:''}); alert('Клуб создан') }
  async function createNews(){ await api<News>('/admin/news',{method:'POST', body:JSON.stringify(news)}); setNews({title:'',content:'',type:'news'}); alert('Новость создана') }
  async function deleteUser(id:number){ await api(`/admin/users/${id}`, {method:'DELETE'}); load() }
  return <>
    <Card><h1>Админ-панель</h1><h2>Пользователи</h2>{users.map(u=><div className="item" key={u.id}><b>{u.email}</b><span>{u.role}</span><button className="danger" onClick={()=>deleteUser(u.id)}>Удалить</button></div>)}</Card>
    <Card><h2>Создать клуб</h2><input placeholder="Название" value={club.name} onChange={e=>setClub({...club,name:e.target.value})}/><textarea placeholder="Описание" value={club.description} onChange={e=>setClub({...club,description:e.target.value})}/><input placeholder="Расписание" value={club.schedule} onChange={e=>setClub({...club,schedule:e.target.value})}/><input placeholder="Контакт" value={club.contact} onChange={e=>setClub({...club,contact:e.target.value})}/><button onClick={createClub}>Создать</button></Card>
    <Card><h2>Создать новость</h2><input placeholder="Заголовок" value={news.title} onChange={e=>setNews({...news,title:e.target.value})}/><textarea placeholder="Текст" value={news.content} onChange={e=>setNews({...news,content:e.target.value})}/><select value={news.type} onChange={e=>setNews({...news,type:e.target.value})}><option>news</option><option>announcement</option><option>event</option><option>deadline</option></select><button onClick={createNews}>Опубликовать</button></Card>
  </>
}
