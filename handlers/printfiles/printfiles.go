package printfiles

import (
	"fmt"
	"net/http"
	"path"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store adds the model file to a draft that started from a link.
func Store(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditPrint(&print)); err != nil {
		return web.Fail(err)
	}
	var form struct {
		File *web.Upload `json:"file"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Invalid("file", lang.Get(r, "Choose a 3MF or STL file."))
	}
	if print.FilePath != nil {
		return web.Invalid("file", lang.Get(r, "This print already has a file."))
	}

	if err := actions.AttachModel(r, &print, form.File); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("prints.show", &print)
}

func Show(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	if print.FilePath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskDownload(storage.From(r), *print.FilePath, fmt.Sprintf("print-%d%s", print.ID, path.Ext(*print.FilePath)))
}
