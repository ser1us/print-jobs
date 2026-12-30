package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

// CommentRead remembers up to which comment a user has read a print.
type CommentRead struct {
	ID            int64
	UserID        int64
	PrintID       int64
	LastCommentID int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// UnreadComments finds what others wrote on the prints that the user can see.
func UnreadComments(ctx context.Context, user *User) *model.Builder[Comment] {
	query := model.Query[Comment]().Where("user_id", "<>", user.ID).
		WhereRaw(`not exists (select 1 from comment_reads where comment_reads.print_id = comments.print_id
			and comment_reads.user_id = ? and comment_reads.last_comment_id >= comments.id)`, user.ID)
	if IsAdmin(ctx, user) {
		return query
	}

	return query.WhereRaw("print_id in (select id from prints where user_id = ?)", user.ID)
}

func MarkRead(ctx context.Context, user *User, last map[int64]int64) error {
	if len(last) == 0 {
		return nil
	}
	reads := make([]CommentRead, 0, len(last))
	for print, comment := range last {
		reads = append(reads, CommentRead{UserID: user.ID, PrintID: print, LastCommentID: comment})
	}
	_, err := model.Upsert(ctx, reads, []string{"user_id", "print_id"}, "last_comment_id")

	return err
}
