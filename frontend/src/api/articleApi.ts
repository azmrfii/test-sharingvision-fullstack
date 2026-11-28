import type { ApiValidationError, Article, ArticlePayload, ArticleStatus } from '../types/article'

const BASE_URL = (import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080').replace(/\/+$/, '')

export class ApiError extends Error {
  status: number
  details?: Record<string, string>

  constructor(message: string, status: number, details?: Record<string, string>) {
    super(message)
    this.status = status
    this.details = details
  }
}

async function handleResponse<T>(res: Response): Promise<T> {
  const text = await res.text()
  const data = text ? JSON.parse(text) : {}

  if (!res.ok) {
    const errBody = data as ApiValidationError
    throw new ApiError(errBody.error || 'Permintaan gagal diproses', res.status, errBody.details)
  }

  return data as T
}

export async function getArticles(
  limit: number,
  offset: number,
  status?: ArticleStatus
): Promise<Article[]> {
  const query = status ? `?status=${encodeURIComponent(status)}` : ''
  const res = await fetch(`${BASE_URL}/article/${limit}/${offset}${query}`)
  return handleResponse<Article[]>(res)
}

export async function getArticleById(id: number): Promise<Article> {
  const res = await fetch(`${BASE_URL}/article/${id}`)
  return handleResponse<Article>(res)
}

export async function createArticle(payload: ArticlePayload): Promise<void> {
  const res = await fetch(`${BASE_URL}/article/`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  await handleResponse<Record<string, never>>(res)
}

export async function updateArticle(id: number, payload: ArticlePayload): Promise<void> {
  const res = await fetch(`${BASE_URL}/article/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  await handleResponse<Record<string, never>>(res)
}

export async function deleteArticle(id: number): Promise<void> {
  const res = await fetch(`${BASE_URL}/article/${id}`, {
    method: 'DELETE',
  })
  await handleResponse<Record<string, never>>(res)
}
