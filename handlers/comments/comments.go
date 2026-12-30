package comments

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/push"
)

type NewComment struct {
	Body string `json:"body"`
}

func (f *NewComment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CommentOnPrint(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewComment]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	comment := models.Comment{PrintID: print.ID, UserID: user.ID, Body: form.Body}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}
	notify(r, user, &print, &comment)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteComment(&comment)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// notify tells the admins what the customer wrote, and the customer what an admin wrote.
func notify(ctx context.Context, author *models.User, print *models.Print, comment *models.Comment) {
	title := func(ctx context.Context) string {
		return lang.Get(ctx, "New comment on :title", "title", print.Title)
	}
	message := author.Name + ": " + shorten(comment.Body)

	if author.ID != print.UserID {
		actions.PushToCustomer(ctx, print, func(ctx context.Context) push.Message {
			return push.Message{Title: title(ctx), Body: message, Path: actions.PrintPath(print)}
		})
	} else if !models.IsOwner(ctx, author) {
		jobs.DispatchNotifyAdmin(ctx, func(ctx context.Context) jobs.NotifyAdmin {
			return jobs.NotifyAdmin{Title: title(ctx), Message: message, Path: actions.PrintPath(print)}
		})
	}
}

func shorten(text string) string {
	runes := []rune(text)
	if len(runes) <= 200 {
		return text
	}

	return string(runes[:200]) + "…"
}
