import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { deleteArticle, getArticles, updateArticle } from '../api/articleApi'
import { EditIcon, TrashIcon } from '../components/Icons'
import type { Article, ArticleStatus } from '../types/article'

const TABS: { key: ArticleStatus; label: string }[] = [
  { key: 'publish', label: 'Published' },
  { key: 'draft', label: 'Drafts' },
  { key: 'thrash', label: 'Trashed' },
]

export function AllPostsPage() {
  const navigate = useNavigate()
  const [activeTab, setActiveTab] = useState<ArticleStatus>('publish')
  const [articles, setArticles] = useState<Article[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [busyId, setBusyId] = useState<number | null>(null)

  const loadArticles = async () => {
    setLoading(true)
    setError('')
    try {
      const data = await getArticles(500, 0)
      setArticles(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal memuat daftar artikel')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void loadArticles()
  }, [])

  const filtered = articles.filter((a) => a.status.toLowerCase() === activeTab)

  const countByStatus = (status: ArticleStatus) =>
    articles.filter((a) => a.status.toLowerCase() === status).length

  const handleTrash = async (article: Article) => {
    setError('')
    setBusyId(article.id)

    try {
      if (article.status.toLowerCase() === 'thrash') {
        const confirmed = window.confirm('Hapus artikel ini secara permanen?')
        if (!confirmed) {
          setBusyId(null)
          return
        }
        await deleteArticle(article.id)
        setArticles((prev) => prev.filter((item) => item.id !== article.id))
      } else {
        await updateArticle(article.id, {
          title: article.title,
          content: article.content,
          category: article.category,
          status: 'thrash',
        })
        setArticles((prev) =>
          prev.map((item) => (item.id === article.id ? { ...item, status: 'thrash' } : item))
        )
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Aksi gagal diproses')
    } finally {
      setBusyId(null)
    }
  }

  return (
    <section className="page">
      <div className="page-header">
        <h1>All Posts</h1>
      </div>

      <div className="tabs" role="tablist">
        {TABS.map((tab) => (
          <button
            key={tab.key}
            type="button"
            role="tab"
            aria-selected={activeTab === tab.key}
            className={activeTab === tab.key ? 'tab-btn active' : 'tab-btn'}
            onClick={() => setActiveTab(tab.key)}
          >
            {tab.label} <span className="tab-count">({countByStatus(tab.key)})</span>
          </button>
        ))}
      </div>

      {activeTab === 'thrash' && (
        <p className="tab-hint">
          Klik ikon edit untuk mengubah atau memulihkan artikel ke Published/Drafts, atau ikon hapus untuk menghapus permanen.
        </p>
      )}

      {error && <div className="alert-error">{error}</div>}

      {loading ? (
        <p className="muted">Memuat artikel...</p>
      ) : (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Title</th>
                <th style={{ width: '200px' }}>Category</th>
                <th style={{ width: '110px' }}>Action</th>
              </tr>
            </thead>
            <tbody>
              {filtered.length === 0 ? (
                <tr>
                  <td colSpan={3} className="empty-cell">
                    Belum ada artikel di tab {TABS.find((t) => t.key === activeTab)?.label}.
                  </td>
                </tr>
              ) : (
                filtered.map((article) => (
                  <tr key={article.id}>
                    <td>{article.title}</td>
                    <td>{article.category}</td>
                    <td>
                      <div className="action-group">
                        <button
                          type="button"
                          className="icon-btn"
                          title={activeTab === 'thrash' ? 'Edit / Pulihkan artikel' : 'Edit artikel'}
                          aria-label={`Edit ${article.title}`}
                          onClick={() => navigate(`/edit/${article.id}`)}
                          disabled={busyId === article.id}
                        >
                          <EditIcon />
                        </button>
                        <button
                          type="button"
                          className="icon-btn danger"
                          title={activeTab === 'thrash' ? 'Hapus permanen' : 'Pindahkan ke Trashed'}
                          aria-label={`Hapus ${article.title}`}
                          onClick={() => void handleTrash(article)}
                          disabled={busyId === article.id}
                        >
                          <TrashIcon />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
