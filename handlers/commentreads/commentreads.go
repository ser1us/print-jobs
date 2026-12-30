// Package commentreads remembers which comments people have read.
package commentreads

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewRead struct {
	CommentID int64 `json:"comment_id"`
}

func (f *NewRead) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CommentID, rule.Required, rule.Min(1)))
}

func Store(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewRead]()
	if err != nil {
		return web.Fail(err)
	}
	if err := models.MarkRead(r, models.CurrentUser(r), map[int64]int64{print.ID: form.CommentID}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
