package reorders

import (
	"crypto/rand"
	"path"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// Store starts a new draft from an earlier print. It gets its own copy of the files, because
// deleting a draft deletes them.
func Store(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReorderPrint(&print)); err != nil {
		return web.Fail(err)
	}

	draft := models.Print{
		UserID:    print.UserID,
		Title:     print.Title,
		Status:    models.PrintDraft,
		SourceURL: print.SourceURL,
		ImageURL:  print.ImageURL,
		Geometry:  print.Geometry,
		Filaments: print.Filaments,
		Quantity:  print.Quantity,
		Notes:     print.Notes,

		ColorWishes:    print.ColorWishes,
		QuoteRequested: print.QuoteRequested,
	}
	name := rand.Text()
	if draft.FilePath, err = copyFile(r, print.FilePath, name); err != nil {
		return web.Fail(err)
	}
	if draft.MeshPath, err = copyFile(r, print.MeshPath, name); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &draft); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", lang.Get(r, "Here's a new copy. Change anything you like, then submit it."))

	return web.RedirectRoute("prints.show", &draft)
}

func copyFile(r *web.Request, source *string, name string) (*string, error) {
	if source == nil {
		return nil, nil
	}
	target := "prints/" + name + path.Ext(*source)

	return &target, storage.From(r).Copy(r, *source, target)
}
