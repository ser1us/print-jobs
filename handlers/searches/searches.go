// Package searches finds prints by what people remember about them.
package searches

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	maxQuery   = 200
	maxResults = 100
)

// Index searches every print for an admin, and only their own ones for everybody else.
func Index(r *web.Request) *web.Response {
	query := []rune(strings.TrimSpace(r.URL.Query().Get("q")))
	search := string(query[:min(len(query), maxQuery)])
	words := strings.Fields(strings.ToLower(search))
	found := []models.Print{}
	if len(words) > 0 {
		user := models.CurrentUser(r)
		visible := model.Query[models.Print]().With("user").WithCount("comments").OrderByDesc("id")
		if models.IsAdmin(r, user) {
			visible = visible.WhereGroup(func(q *model.Builder[models.Print]) *model.Builder[models.Print] {
				return q.WhereNe("status", models.PrintDraft).OrWhereEq("user_id", user.ID)
			})
		} else {
			visible = visible.WhereEq("user_id", user.ID)
		}
		prints, err := visible.Get(r)
		if err != nil {
			return web.Fail(err)
		}
		// SQLite's like doesn't ignore the case of umlauts, so this compares the texts here...
		found = slices.DeleteFunc(prints, func(print models.Print) bool { return !matches(&print, words) })
	}

	return inertia.Render("Search", inertia.Props{
		"query": search, "prints": found[:min(len(found), maxResults)], "total": len(found),
	})
}

// matches reports whether each word is somewhere in the print. A word like #12 is only a number.
func matches(print *models.Print, words []string) bool {
	id := strconv.FormatInt(print.ID, 10)
	text := strings.ToLower(searchText(print))
	for _, word := range words {
		if number, ok := strings.CutPrefix(word, "#"); ok && number != "" {
			if number != id {
				return false
			}
		} else if word != id && !strings.Contains(text, word) {
			return false
		}
	}

	return true
}

func searchText(print *models.Print) string {
	parts := []string{print.Title}
	for _, text := range []*string{print.Notes, print.TrackingCode, print.SourceURL} {
		if text != nil {
			parts = append(parts, *text)
		}
	}
	if print.User != nil {
		parts = append(parts, print.User.Name, print.User.Email)
	}
	if print.Filaments != nil {
		for _, filament := range print.Filaments.V {
			parts = append(parts, filament.Vendor, filament.Name, filament.Material)
		}
	}

	return strings.Join(parts, "\n")
}
