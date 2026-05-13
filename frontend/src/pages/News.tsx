import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { News as NewsType } from '../types'
import Card from '../components/Card'

export default function News() {
  const [news, setNews] = useState<NewsType[]>([])
  useEffect(()=>{ api<NewsType[]>('/news').then(setNews) }, [])
  return <><h1>Новости колледжа</h1>{news.map(n=><Card key={n.id}><span className="badge">{n.type}</span><h2>{n.title}</h2><p>{n.content}</p></Card>)}</>
}
