import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { ApiError, createArticle, getArticleById, updateArticle } from '../api/articleApi'
import type { ArticleStatus } from '../types/article'

interface FieldErrors {
  title?: string
  content?: string
  category?: string
}

export function ArticleFormPage() {
  const { id } = useParams()
  const isEdit = Boolean(id)
  const navigate = useNavigate()

  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [category, setCategory] = useState('')
  const [currentStatus, setCurrentStatus] = useState<ArticleStatus | null>(null)
  const [loading, setLoading] = useState(isEdit)
  const [submitting, setSubmitting] = useState(false)
  const [generalError, setGeneralError] = useState('')
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({})

  useEffect(() => {
    if (!id) {
      setTitle('')
      setContent('')
      setCategory('')
      setCurrentStatus(null)
      setFieldErrors({})
      setGeneralError('')
      setLoading(false)
      return
    }

    const articleId = Number(id)
    if (Number.isNaN(articleId)) {
      setGeneralError('ID artikel tidak valid')
      setLoading(false)
      return
    }

    setLoading(true)
    setGeneralError('')
    getArticleById(articleId)
      .then((article) => {
        setTitle(article.title)
        setContent(article.content)
        setCategory(article.category)
        setCurrentStatus(article.status)
      })
      .catch((err) => {
        setGeneralError(err instanceof Error ? err.message : 'Gagal memuat artikel')
      })
      .finally(() => setLoading(false))
  }, [id])

  const validate = (): FieldErrors => {
    const errs: FieldErrors = {}
    const t = title.trim()
    const c = content.trim()
    const cat = category.trim()

    if (!t) errs.title = 'Title wajib diisi'
    else if (t.length < 20) errs.title = 'Title minimal 20 karakter'
    else if (t.length > 200) errs.title = 'Title maksimal 200 karakter'

    if (!c) errs.content = 'Content wajib diisi'
    else if (c.length < 200) errs.content = 'Content minimal 200 karakter'

    if (!cat) errs.category = 'Category wajib diisi'
    else if (cat.length < 3) errs.category = 'Category minimal 3 karakter'
    else if (cat.length > 100) errs.category = 'Category maksimal 100 karakter'

    return errs
  }

  const handleSubmit = async (status: Extract<ArticleStatus, 'publish' | 'draft'>) => {
    setGeneralError('')
    const errs = validate()
    setFieldErrors(errs)
    if (Object.keys(errs).length > 0) return

    setSubmitting(true)
    try {
      const payload = {
        title: title.trim(),
        content: content.trim(),
        category: category.trim(),
        status,
      }

      if (isEdit && id) {
        await updateArticle(Number(id), payload)
      } else {
        await createArticle(payload)
      }
      navigate('/')
    } catch (err) {
      if (err instanceof ApiError && err.details) {
        setFieldErrors({
          title: err.details.title,
          content: err.details.content,
          category: err.details.category,
        })
      }
      setGeneralError(err instanceof Error ? err.message : 'Gagal menyimpan artikel')
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return (
      <section className="page">
        <p className="muted">Memuat artikel...</p>
      </section>
    )
  }

  return (
    <section className="page">
      <div className="page-header">
        <h1>{isEdit ? 'Edit Article' : 'Add New'}</h1>
      </div>

      {isEdit && currentStatus === 'thrash' && (
        <p className="tab-hint">
          Artikel ini sedang berada di Trashed. Pilih Publish atau Draft untuk memulihkannya.
        </p>
      )}

      {generalError && <div className="alert-error">{generalError}</div>}

      <form className="article-form" onSubmit={(e) => e.preventDefault()}>
        <div className="form-group">
          <label htmlFor="title">Title</label>
          <input
            id="title"
            type="text"
            value={title}
            maxLength={200}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Masukkan judul artikel (min. 20 karakter)"
          />
          <div className="field-meta">
            <span className="field-error">{fieldErrors.title || ''}</span>
            <span className="char-count">{title.trim().length} / min. 20 karakter</span>
          </div>
        </div>

        <div className="form-group">
          <label htmlFor="category">Category</label>
          <input
            id="category"
            type="text"
            value={category}
            maxLength={100}
            onChange={(e) => setCategory(e.target.value)}
            placeholder="Masukkan kategori (min. 3 karakter)"
          />
          <div className="field-meta">
            <span className="field-error">{fieldErrors.category || ''}</span>
            <span className="char-count">{category.trim().length} / min. 3 karakter</span>
          </div>
        </div>

        <div className="form-group">
          <label htmlFor="content">Content</label>
          <textarea
            id="content"
            rows={10}
            value={content}
            onChange={(e) => setContent(e.target.value)}
            placeholder="Tulis isi artikel (min. 200 karakter)"
          />
          <div className="field-meta">
            <span className="field-error">{fieldErrors.content || ''}</span>
            <span className="char-count">{content.trim().length} / min. 200 karakter</span>
          </div>
        </div>

        <div className="form-actions">
          <button
            type="button"
            className="btn-primary"
            disabled={submitting}
            onClick={() => void handleSubmit('publish')}
          >
            Publish
          </button>
          <button
            type="button"
            className="btn-secondary"
            disabled={submitting}
            onClick={() => void handleSubmit('draft')}
          >
            Draft
          </button>
        </div>
      </form>
    </section>
  )
}
