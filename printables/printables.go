// Package printables looks up public models on Printables. The files themselves need a person to
// download them, because Printables protects downloads with a captcha.
package printables

import (
	"context"
	"errors"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

const (
	apiURL   = "https://api.printables.com/graphql/"
	mediaURL = "https://media.printables.com/"
	query    = "query($id:ID!){print(id:$id){name image{filePath}}}"
)

var ErrNotFound = errors.New("printables: model not found")

var modelPath = regexp.MustCompile(`^(?:/[a-z]{2})?/model/(\d+)`)

type Model struct {
	Name     string
	ImageURL string
}

// ModelID returns the model a link points to, or false when it isn't a Printables model.
func ModelID(link string) (string, bool) {
	parsed, err := url.Parse(link)
	if err != nil || (parsed.Hostname() != "printables.com" && parsed.Hostname() != "www.printables.com") {
		return "", false
	}
	match := modelPath.FindStringSubmatch(parsed.Path)
	if match == nil {
		return "", false
	}

	return match[1], true
}

func Find(ctx context.Context, id string) (*Model, error) {
	response, err := httpclient.Timeout(5 * time.Second).
		JSON(map[string]any{"query": query, "variables": map[string]string{"id": id}}).
		PostJSON[struct {
		Data struct {
			Print *struct {
				Name  string `json:"name"`
				Image *struct {
					FilePath string `json:"filePath"`
				} `json:"image"`
			} `json:"print"`
		} `json:"data"`
	}](ctx, apiURL)
	if err != nil {
		return nil, err
	}
	found := response.Data.Print
	if found == nil {
		return nil, ErrNotFound
	}

	model := &Model{Name: found.Name}
	if found.Image != nil && found.Image.FilePath != "" {
		model.ImageURL = thumbnail(found.Image.FilePath)
	}

	return model, nil
}

// thumbnail returns the resized copy of a photo, because the originals can be several megabytes.
func thumbnail(filePath string) string {
	directory, file := path.Split(filePath)
	extension := path.Ext(file)
	name := strings.TrimSuffix(file, extension) + ".webp"
	link := url.URL{Path: directory + "thumbs/inside/1280x960/" + strings.ToLower(strings.TrimPrefix(extension, ".")) + "/" + name}

	return mediaURL + strings.TrimPrefix(link.EscapedPath(), "/")
}
