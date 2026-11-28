import { useEffect, useState } from 'react'
import { getArticles } from '../api/articleApi'
import type { Article } from '../types/article'

const PAGE_SIZE = 5

export function PreviewPage() {
  const [page, setPage] = useState(1)
  const [articles, setArticles] = useState<Article[]>([])
  const [hasNext, setHasNext] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    const offset = (page - 1) * PAGE_SIZE
    setLoading(true)
    setError('')

    getArticles(PAGE_SIZE + 1, offset, 'publish')
      .then((data) => {
        setHasNext(data.length > PAGE_SIZE)
        setArticles(data.slice(0, PAGE_SIZE))
      })
      .catch((err) => {
        setError(err instanceof Error ? err.message : 'Gagal memuat artikel')
      })
      .finally(() => setLoading(false))
  }, [page])

  const formatDate = (iso: string) => {
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return d.toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    })
  }

  return (
    <section className="page">
      <div className="page-header">
        <h1>Preview</h1>
      </div>

      {error && <div className="alert-error">{error}</div>}

      {loading ? (
        <p className="muted">Memuat artikel...</p>
      ) : articles.length === 0 ? (
        <p className="muted">Belum ada artikel yang dipublikasikan.</p>
      ) : (
        <div className="blog-list">
          {articles.map((article) => (
            <article key={article.id} className="blog-item">
              <h2 className="blog-title">{article.title}</h2>
              <div className="blog-meta">
                <span>{article.category}</span>
                {article.created_date && <span>&middot; {formatDate(article.created_date)}</span>}
              </div>
              <p className="blog-content">{article.content}</p>
            </article>
          ))}
        </div>
      )}

      {(page > 1 || hasNext) && (
        <div className="pagination">
          <button
            type="button"
            className="btn-secondary"
            disabled={page === 1 || loading}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
          >
            Sebelumnya
          </button>
          <span className="page-indicator">Halaman {page}</span>
          <button
            type="button"
            className="btn-secondary"
            disabled={!hasNext || loading}
            onClick={() => setPage((p) => p + 1)}
          >
            Berikutnya
          </button>
        </div>
      )}
    </section>
  )
}
