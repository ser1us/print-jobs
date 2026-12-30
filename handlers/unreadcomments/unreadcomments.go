package unreadcomments

import (
	"go.laravel.com/web"

	"app/models"
)

// Destroy marks everything as read.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	comments, err := models.UnreadComments(r, user).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	last := map[int64]int64{}
	for _, comment := range comments {
		last[comment.PrintID] = max(last[comment.PrintID], comment.ID)
	}
	if err := models.MarkRead(r, user, last); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
