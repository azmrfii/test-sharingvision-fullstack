package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Article struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`
	CreatedDate time.Time `json:"created_date"`
	UpdatedDate time.Time `json:"updated_date"`
	Status      string    `json:"status"`
}

type ArticleRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

func (r *ArticleRequest) Normalize() {
	r.Title = strings.TrimSpace(r.Title)
	r.Content = strings.TrimSpace(r.Content)
	r.Category = strings.TrimSpace(r.Category)
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
}

func (r *ArticleRequest) Validate() map[string]string {
	r.Normalize()
	errs := make(map[string]string)

	titleLen := utf8.RuneCountInString(r.Title)
	if titleLen == 0 {
		errs["title"] = "Title wajib diisi"
	} else if titleLen < 20 {
		errs["title"] = "Title minimal 20 karakter"
	} else if titleLen > 200 {
		errs["title"] = "Title maksimal 200 karakter"
	}

	contentLen := utf8.RuneCountInString(r.Content)
	if contentLen == 0 {
		errs["content"] = "Content wajib diisi"
	} else if contentLen < 200 {
		errs["content"] = "Content minimal 200 karakter"
	}

	categoryLen := utf8.RuneCountInString(r.Category)
	if categoryLen == 0 {
		errs["category"] = "Category wajib diisi"
	} else if categoryLen < 3 {
		errs["category"] = "Category minimal 3 karakter"
	} else if categoryLen > 100 {
		errs["category"] = "Category maksimal 100 karakter"
	}

	if r.Status == "" {
		errs["status"] = "Status wajib diisi"
	} else if r.Status != "publish" && r.Status != "draft" && r.Status != "thrash" {
		errs["status"] = "Status harus memilih antara: publish, draft, atau thrash"
	}

	return errs
}
