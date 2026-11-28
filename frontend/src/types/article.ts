export type ArticleStatus = 'publish' | 'draft' | 'thrash'

export interface Article {
  id: number
  title: string
  content: string
  category: string
  created_date: string
  updated_date: string
  status: ArticleStatus
}

export interface ArticlePayload {
  title: string
  content: string
  category: string
  status: ArticleStatus
}

export interface ApiValidationError {
  error: string
  details?: Record<string, string>
}
