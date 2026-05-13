export type Role = 'student' | 'admin'

export interface User {
  id: number
  email: string
  role: Role
  first_name: string
  last_name: string
  group_name: string
  course: string
  direction: string
  avatar_url: string
  bio: string
  interests: string
}

export interface Post {
  id: number
  user_id: number
  user?: User
  content: string
  image_url: string
  created_at: string
  comments?: Comment[]
  reactions?: Reaction[]
}

export interface Comment { id: number; post_id: number; user_id: number; user?: User; text: string; created_at: string }
export interface Reaction { id: number; post_id: number; user_id: number; type: string }
export interface Club { id: number; name: string; description: string; schedule: string; contact: string; image_url: string }
export interface News { id: number; title: string; content: string; type: string; created_at: string }
export interface Message { id: number; from_user_id: number; to_user_id: number; text: string; created_at: string }
