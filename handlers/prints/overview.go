package prints

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// maxUnread is how many unread comments the overview lists.
const maxUnread = 100

type unreadComment struct {
	ID        int64     `json:"id"`
	PrintID   int64     `json:"print_id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

func unreadComments(ctx context.Context, user *models.User) ([]unreadComment, error) {
	comments, err := models.UnreadComments(ctx, user).With("user", "print").OrderByDesc("id").Limit(maxUnread).Get(ctx)
	if err != nil {
		return nil, err
	}
	unread := make([]unreadComment, len(comments))
	for i, comment := range comments {
		unread[i] = unreadComment{
			ID: comment.ID, PrintID: comment.PrintID, Title: comment.Print.Title,
			Author: comment.User.Name, Body: comment.Body, CreatedAt: comment.CreatedAt,
		}
	}

	return unread, nil
}

// printsAhead returns, by print ID, how many prints come before each one that still waits. The
// ones on a printer count for everybody, and the rest go in the order they were sent. Quotes that
// wait for an answer don't hold anybody up.
func printsAhead(ctx context.Context) (map[int64]int, error) {
	queue, err := model.Query[models.Print]().WhereIn("status", models.QueuedStatuses).WhereNe("status", models.PrintQuoted).
		OrderBy("submitted_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	printing := 0
	for _, print := range queue {
		if print.Status == models.PrintPrinting {
			printing++
		}
	}
	ahead := map[int64]int{}
	for _, print := range queue {
		if print.Status != models.PrintPrinting {
			ahead[print.ID] = printing + len(ahead)
		}
	}

	return ahead, nil
}

// paidSummary describes the year that the board shows in its column of paid prints.
type paidSummary struct {
	Year   int   `json:"year"`
	Years  []int `json:"years"`
	Rappen int64 `json:"rappen"`
}

// paidPrints returns the handed over prints that were paid in the year from the address, or in
// this year.
func paidPrints(r *web.Request) ([]models.Print, paidSummary, error) {
	now := date.Now(r)
	summary := paidSummary{Year: now.Year(), Years: []int{now.Year()}}
	all, err := model.Query[models.Print]().With("user").WithCount("comments").
		WhereEq("status", models.PrintCollected).WhereNotNull("paid_at").
		OrderByDesc("paid_at").OrderByDesc("id").Get(r)
	if err != nil {
		return nil, summary, err
	}
	yearOf := func(print models.Print) int { return print.PaidAt.In(now.Location()).Year() }
	for _, print := range all {
		if year := yearOf(print); !slices.Contains(summary.Years, year) {
			summary.Years = append(summary.Years, year)
		}
	}
	slices.Sort(summary.Years)
	slices.Reverse(summary.Years)
	if year, err := strconv.Atoi(r.URL.Query().Get("year")); err == nil && slices.Contains(summary.Years, year) {
		summary.Year = year
	}

	paid := slices.DeleteFunc(all, func(print models.Print) bool { return yearOf(print) != summary.Year })
	for _, print := range paid {
		if print.PriceRappen != nil {
			summary.Rappen += *print.PriceRappen
		}
	}

	return paid, summary, nil
}
