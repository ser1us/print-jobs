package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCustomersDeleteTheirPrintsUntilThePriceIsAgreed(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := sentPrint(t, client, &customer)
	client.Refresh(&print)
	client.ActingAs(&customer).Post(path(print, "/comments"), url.Values{"body": {"Hello"}}).AssertValid()
	move := func(status string) {
		client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {status}, "price": {"10"}}).AssertValid()
	}

	client.ActingAs(&boss).Delete(path(print, "")).AssertNotFound()
	for _, status := range []string{"accepted", "printing", "done", "collected"} {
		move(status)
		client.ActingAs(&customer).Delete(path(print, "")).AssertForbidden()
	}
	client.ActingAs(&boss).Put(path(print, "/payment"), nil).AssertValid()
	move("declined")
	client.ActingAs(&customer).Delete(path(print, "")).AssertForbidden()
	client.ActingAs(&boss).Delete(path(print, "/payment")).AssertValid()

	client.ActingAs(&customer).Delete(path(print, "")).AssertRedirect("/")
	client.ActingAs(&customer).Get(path(print, "")).AssertNotFound()
	if exists, err := storage.Exists(client.Context(), *print.FilePath); err != nil || exists {
		t.Errorf("the file should be gone, exists = %v, error = %v", exists, err)
	}
	if left, err := model.Query[models.Comment]().Count(client.Context()); err != nil || left != 0 {
		t.Errorf("comments left = %d, error = %v", left, err)
	}

	for _, status := range []string{"submitted", "quoted"} {
		print = sentPrint(t, client, &customer)
		move(status)
		client.ActingAs(&customer).Delete(path(print, "")).AssertRedirect("/")
		client.ActingAs(&customer).Get(path(print, "")).AssertNotFound()
	}
}
