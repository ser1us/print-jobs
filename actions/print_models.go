package actions

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/stl"
	"app/threemf"
)

// AttachModel reads an uploaded 3MF or STL file and stores it with its preview. The caller saves the
// print. A file that can't be read is a validation error on "file".
func AttachModel(ctx context.Context, print *models.Print, upload *web.Upload) error {
	geometry, extension, err := readModel(upload)
	if err != nil {
		slog.InfoContext(ctx, "rejected a model upload", "error", err)

		return &web.InputError{Fields: validation.Errors{{
			Field: "file", Messages: []string{lang.Get(ctx, "This doesn't look like a 3MF or STL file we can read. Try exporting it again.")},
		}}}
	}

	return storeModel(ctx, print, upload, extension, geometry)
}

// readModel goes by the content, because the file name may be wrong.
func readModel(upload *web.Upload) (geometry *threemf.Model, extension string, err error) {
	file, err := upload.Open()
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, "", err
	}

	var start [2]byte
	if _, err := file.ReadAt(start[:], 0); err != nil {
		return nil, "", err
	}
	if string(start[:]) == "PK" {
		geometry, err = threemf.Read(file, info.Size())

		return geometry, ".3mf", err
	}
	geometry, err = stl.Read(file, info.Size())

	return geometry, ".stl", err
}

func storeModel(ctx context.Context, print *models.Print, upload *web.Upload, extension string, geometry *threemf.Model) error {
	name := rand.Text()
	filePath, err := upload.StoreAs(ctx, storage.From(ctx), "prints", name+extension)
	if err != nil {
		return err
	}

	mesh, writer := io.Pipe()
	go func() { writer.CloseWithError(geometry.WriteMesh(writer)) }()
	meshPath := "prints/" + name + ".mesh"
	err = storage.From(ctx).WriteStream(ctx, meshPath, mesh)
	mesh.Close()
	if err != nil {
		return err
	}

	print.FilePath, print.MeshPath = &filePath, &meshPath
	print.Geometry = &db.JSON[models.PrintGeometry]{V: models.PrintGeometry{
		Volume:        geometry.Volume,
		Area:          geometry.Area,
		Size:          geometry.Size,
		SlicedGrams:   geometry.SlicedGrams,
		SlicedSeconds: geometry.SlicedSeconds,
		Largest:       geometry.Largest,
		Slots:         slots(geometry),
	}}

	return nil
}

func slots(geometry *threemf.Model) []models.PrintSlot {
	slots := make([]models.PrintSlot, len(geometry.Slots))
	for i, slot := range geometry.Slots {
		slots[i] = models.PrintSlot{Color: slot.Color, Triangles: slot.Triangles, Share: slot.Share}
	}

	return slots
}
