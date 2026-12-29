// Package locales answers each visitor in their language.
package locales

import (
	"slices"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
)

const Cookie = "locale"

var All = []string{"en", "de"}

// Choose takes the language of the account, then of the cookie, then of the browser.
func Choose(r *web.Request, next web.Next) *web.Response {
	locale := r.PreferredLocale()
	if cookie, err := r.Cookie(Cookie); err == nil && slices.Contains(All, cookie.Value) {
		locale = cookie.Value
	}
	if user := models.CurrentUser(r); user != nil && user.Locale != nil {
		locale = *user.Locale
	}

	return next(r.WithContext(lang.WithLocale(r, locale)))
}
