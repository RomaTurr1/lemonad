import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { Post } from '../types'
import { useAuth } from '../context/AuthContext'
import Card from '../components/Card'

export default function Feed() {
  const { user } = useAuth()
  const [posts, setPosts] = useState<Post[]>([])
  const [content, setContent] = useState('')
  const [commentText, setCommentText] = useState<Record<number,string>>({})

  const load = () => api<Post[]>('/posts').then(setPosts)
  useEffect(() => { load() }, [])

  async function createPost(e: React.FormEvent) {
    e.preventDefault(); if (!content.trim()) return
    await api<Post>('/posts', { method: 'POST', body: JSON.stringify({ content }) })
    setContent(''); load()
  }
  async function remove(id: number) { await api(`/posts/${id}`, { method: 'DELETE' }); load() }
  async function react(id: number) { await api(`/posts/${id}/reactions`, { method:'POST', body: JSON.stringify({ type:'like' }) }); load() }
  async function comment(id: number) { await api(`/posts/${id}/comments`, { method:'POST', body: JSON.stringify({ text: commentText[id] }) }); setCommentText({...commentText,[id]:''}); load() }

  return <>
    <Card><h1>Лента постов</h1><form onSubmit={createPost} className="form"><textarea value={content} onChange={e=>setContent(e.target.value)} placeholder="Что нового в колледже?"/><button>Опубликовать</button></form></Card>
    {posts.map(p => <Card key={p.id}>
      <h3>{p.user?.first_name || 'Студент'} {p.user?.last_name}</h3>
      <p>{p.content}</p>
      <p className="muted">❤️ {p.reactions?.length || 0} · 💬 {p.comments?.length || 0}</p>
      <button onClick={()=>react(p.id)}>Лайк</button>
      {user?.id === p.user_id || user?.role === 'admin' ? <button className="danger" onClick={()=>remove(p.id)}>Удалить</button> : null}
      <div className="comments">{p.comments?.map(c => <p key={c.id}><b>{c.user?.first_name || 'User'}:</b> {c.text}</p>)}</div>
      <div className="row"><input placeholder="Комментарий" value={commentText[p.id] || ''} onChange={e=>setCommentText({...commentText,[p.id]:e.target.value})}/><button onClick={()=>comment(p.id)}>Отправить</button></div>
    </Card>)}
  </>
}
