package meshes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	if print.MeshPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *print.MeshPath)
}
