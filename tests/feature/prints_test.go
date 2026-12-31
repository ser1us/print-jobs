package feature_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const tetrahedron = `<model unit="millimeter"><resources><object id="1"><mesh>
<vertices><vertex x="0" y="0" z="0"/><vertex x="60" y="0" z="0"/><vertex x="0" y="60" z="0"/><vertex x="0" y="0" z="60"/></vertices>
<triangles><triangle v1="0" v2="2" v3="1"/><triangle v1="0" v2="1" v3="3"/><triangle v1="0" v2="3" v3="2"/><triangle v1="1" v2="2" v3="3"/></triangles>
</mesh></object></resources><build><item objectid="1"/></build></model>`

func modelFile(t *testing.T) webtest.File {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	w, err := archive.Create("3D/3dmodel.model")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(tetrahedron)); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: "file", Name: "Tetra.3mf", Content: buffer.Bytes()}
}

func fakeSpoolman(client *laraveltest.Client) {
	spool := func(id int, name string, remaining float64) map[string]any {
		return map[string]any{
			"id": id, "archived": false, "location": "Shelf", "remaining_weight": remaining,
			"filament": map[string]any{
				"id": id, "name": name, "material": "PLA", "price": 20, "weight": 1000,
				"density": 1.24, "color_hex": "FF0000", "vendor": map[string]any{"name": "Sunlu"},
			},
		}
	}
	httpclienttest.New(client).Respond("spoolman.test/*", httpclienttest.JSON([]any{spool(7, "Red", 500), spool(8, "Nearly empty", 1), spool(9, "Teal", 500)}))
}

func admin(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(user *models.User) { user.Email = "boss@example.com" })
}

func upload(t *testing.T, client *laraveltest.Client, user *models.User) models.Print {
	t.Helper()
	client.ActingAs(user).Upload("/prints", nil, modelFile(t))
	print, err := model.Query[models.Print]().WhereEq("user_id", user.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return print
}

func path(print models.Print, suffix string) string {
	return fmt.Sprintf("/prints/%d%s", print.ID, suffix)
}

func submission(filament int) url.Values {
	return url.Values{"filament_ids[]": {strconv.Itoa(filament)}, "quantity": {"2"}, "notes": {"Thanks"}}
}

func TestGuestsMustLogIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/prints/create").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Login").AssertProp("devLogin", false)
	client.Post("/dev-login", url.Values{"email": {"boss@example.com"}}).AssertNotFound()
}

func TestUploadingAndSubmittingAPrint(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user := client.Create(factories.User)

	print := upload(t, client, &user)
	if print.Title != "Tetra" || print.Geometry == nil || int(print.Geometry.V.Volume) != 36000 {
		t.Fatalf("unexpected print %+v", print)
	}

	client.ActingAs(&user).Get(path(print, "")).AssertOK().AssertInertia("Prints/Show").AssertProp("filaments.0.name", "Nearly empty")
	client.ActingAs(&user).Get(path(print, "/mesh")).AssertOK()

	client.ActingAs(&user).Post(path(print, "/submission"), submission(99)).AssertInvalid("filament_ids")
	client.ActingAs(&user).Post(path(print, "/submission"), submission(7)).AssertRedirect(path(print, ""))

	client.Refresh(&print)
	if print.Status != models.PrintSubmitted || print.EstimateRappen == nil || *print.EstimateRappen <= 0 {
		t.Fatalf("unexpected print after submitting: %+v", print)
	}
	client.ActingAs(&user).Post(path(print, "/submission"), submission(7)).AssertForbidden()
}

func TestRejectsUnusableInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/prints", url.Values{}).AssertInvalid("file")
	client.ActingAs(&user).Post("/prints", url.Values{"source_url": {"javascript:alert(1)"}}).AssertInvalid("source_url")
	client.ActingAs(&user).Upload("/prints", nil, webtest.FakeFile("file", "fake.3mf", 10)).AssertInvalid("file")
	client.AssertDatabaseCount("prints", 0)
}

func TestALinkAloneIsEnough(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/prints", url.Values{"source_url": {"https://makerworld.com/en/models/1"}})
	client.AssertDatabaseHas("prints", db.Values{"title": "Model from makerworld.com", "file_path": nil})
}

func TestPrintablesLinksGetANameAndAPhoto(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("api.printables.com/*", httpclienttest.NewSequence(
		httpclienttest.JSON(map[string]any{"data": map[string]any{"print": map[string]any{
			"name": "3D BENCHY", "image": map[string]any{"filePath": "media/prints/3161/images/1/benchy.jpg"},
		}}}),
		httpclienttest.Status(500),
	))
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/prints", url.Values{"source_url": {"https://www.printables.com/model/3161-3d-benchy"}})
	client.AssertDatabaseHas("prints", db.Values{
		"title":     "3D BENCHY",
		"image_url": "https://media.printables.com/media/prints/3161/images/1/thumbs/inside/1280x960/jpg/benchy.webp",
	})

	client.ActingAs(&user).Post("/prints", url.Values{"source_url": {"https://www.printables.com/model/3161-3d-benchy"}})
	client.AssertDatabaseHas("prints", db.Values{"title": "Model from www.printables.com", "image_url": nil})
}

func TestAddingTheFileToALink(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	client.ActingAs(&user).Post("/prints", url.Values{"source_url": {"https://makerworld.com/en/models/1"}})
	print, err := model.Query[models.Print]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&stranger).Upload(path(print, "/file"), nil, modelFile(t)).AssertNotFound()
	client.ActingAs(&user).Upload(path(print, "/file"), nil, webtest.File{Field: "file", Name: "bad.3mf", Content: []byte("nope")}).AssertInvalid("file")
	client.ActingAs(&user).Upload(path(print, "/file"), nil, modelFile(t)).AssertRedirect(path(print, ""))
	client.ActingAs(&user).Get(path(print, "/mesh")).AssertOK()
	client.ActingAs(&user).Upload(path(print, "/file"), nil, modelFile(t)).AssertInvalid("file")
}

func TestOthersCantSeeAPrint(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	owner, stranger, boss := client.Create(factories.User), client.Create(factories.User), admin(client)
	print := upload(t, client, &owner)

	client.ActingAs(&boss).Get(path(print, "")).AssertNotFound()
	client.ActingAs(&owner).Post(path(print, "/submission"), submission(7))

	for _, page := range []string{"", "/mesh", "/file"} {
		client.ActingAs(&stranger).Get(path(print, page)).AssertNotFound()
		client.ActingAs(&boss).Get(path(print, page)).AssertOK()
	}
	client.ActingAs(&stranger).Delete(path(print, "")).AssertNotFound()
	client.ActingAs(&stranger).Get("/").AssertOK().AssertProp("prints", []any{})
}

func TestOnlyAdminsReviewPrints(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	owner, boss := client.Create(factories.User), admin(client)
	print := upload(t, client, &owner)
	client.ActingAs(&owner).Post(path(print, "/submission"), submission(7))

	review := url.Values{"status": {"accepted"}, "price": {"4.35"}, "paid": {"true"}}
	client.ActingAs(&owner).Put(path(print, "/review"), review).AssertNotFound()
	client.ActingAs(&boss).Put(path(print, "/review"), url.Values{"status": {"accepted"}}).AssertInvalid("price")
	client.ActingAs(&boss).Put(path(print, "/review"), url.Values{"status": {"draft"}}).AssertInvalid("status")
	client.ActingAs(&boss).Put(path(print, "/review"), review).AssertRedirect(path(print, ""))

	client.Refresh(&print)
	if print.Status != models.PrintAccepted || *print.PriceRappen != 435 || print.PaidAt == nil {
		t.Fatalf("unexpected review result %+v", print)
	}
}

func TestDeletingADraft(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	print := upload(t, client, &user)

	client.ActingAs(&user).Delete(path(print, "")).AssertRedirect("/")
	client.AssertModelMissing(&print)
}

func TestAdminsMovePrintsAcrossTheBoard(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	owner, boss := client.Create(factories.User), admin(client)
	print := upload(t, client, &owner)
	client.ActingAs(&owner).Post(path(print, "/submission"), submission(7))

	client.ActingAs(&boss).Get("/").AssertOK().AssertInertia("Prints/Board").AssertProp("prints.0.title", "Tetra")
	client.ActingAs(&owner).Get("/").AssertOK().AssertInertia("Prints/Index")

	client.ActingAs(&owner).Put(path(print, "/status"), url.Values{"status": {"accepted"}}).AssertNotFound()
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"draft"}}).AssertInvalid("status")

	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"declined"}, "reason": {"Too big"}})
	client.Refresh(&print)
	if print.Status != models.PrintDeclined || print.DeclineReason == nil || *print.DeclineReason != "Too big" {
		t.Fatalf("unexpected declined print %+v", print)
	}

	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}}).AssertInvalid("price")
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"12.35"}})
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"printing"}})
	client.Refresh(&print)
	if print.Status != models.PrintPrinting || print.DeclineReason != nil || *print.PriceRappen != 1235 {
		t.Fatalf("unexpected accepted print %+v", print)
	}
}

func TestPaymentDetailsAreOnlyShownForUnpaidFinishedPrints(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	owner, boss := client.Create(factories.User), admin(client)
	print := upload(t, client, &owner)
	client.ActingAs(&owner).Post(path(print, "/submission"), submission(7))

	client.ActingAs(&owner).Get(path(print, "")).AssertPropMissing("bankAccount")
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"12.35"}})
	for _, status := range []string{"accepted", "printing"} {
		client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {status}}).AssertValid()
		client.ActingAs(&owner).Get(path(print, "")).AssertPropMissing("bankAccount").AssertPropMissing("twintPhone")
	}
	for _, status := range []string{"done", "collected"} {
		client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {status}}).AssertValid()
		client.ActingAs(&owner).Get(path(print, "")).
			AssertProp("bankAccount.iban", "CH93 0076 2011 6238 5295 7").AssertProp("twintPhone", "+41 00 000 00 00")
	}

	client.ActingAs(&boss).Put(path(print, "/review"), url.Values{"status": {"done"}, "price": {"12.35"}, "paid": {"true"}})
	client.ActingAs(&owner).Get(path(print, "")).AssertPropMissing("bankAccount").AssertPropMissing("twintPhone")
}

func TestPrintsWithoutAnEstimateNeedAPriceFirst(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	client.ActingAs(&boss).Post("/prints", url.Values{"source_url": {"https://www.printables.com/model/1"}})
	print, err := model.Query[models.Print]().WhereEq("user_id", boss.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&boss).Post(path(print, "/submission"), submission(7))

	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}}).AssertInvalid("price")
}

func TestMulticolourPrintsNeedAFilamentPerColour(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user, boss := client.Create(factories.User), admin(client)
	print := upload(t, client, &user)
	big := client.Create(factories.Printer, func(printer *models.Printer) { printer.Width, printer.Colors = 270, 4 })
	small := client.Create(factories.Printer)
	print.Geometry.V.Slots = []models.PrintSlot{{Color: "#FFFFFF", Triangles: 2, Share: 0.75}, {Triangles: 2, Share: 0.25}}
	if err := model.Save(client.Context(), &print); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post(path(print, "/submission"), submission(7)).AssertInvalid("filament_ids")
	client.ActingAs(&user).Post(path(print, "/submission"), url.Values{"filament_ids[]": {"7", "9"}, "quantity": {"1"}})
	client.Refresh(&print)
	if print.Status != models.PrintSubmitted || len(print.Filaments.V) != 2 || print.Filaments.V[0].Grams <= print.Filaments.V[1].Grams {
		t.Fatalf("unexpected print %+v", print)
	}
	if print.PrinterID == nil || *print.PrinterID != big.ID {
		t.Errorf("two colours should go to the big printer, got %v", print.PrinterID)
	}

	choice := url.Values{"printer_id": {strconv.FormatInt(small.ID, 10)}}
	client.ActingAs(&user).Put(path(print, "/printer"), choice).AssertNotFound()
	client.ActingAs(&boss).Put(path(print, "/printer"), url.Values{"printer_id": {"999"}}).AssertInvalid("printer_id")
	client.ActingAs(&boss).Put(path(print, "/printer"), choice)
	client.Refresh(&print)
	if *print.PrinterID != small.ID {
		t.Errorf("printer = %v", *print.PrinterID)
	}

	client.ActingAs(&boss).Delete("/printers/" + strconv.FormatInt(small.ID, 10))
	client.Refresh(&print)
	if print.PrinterID != nil {
		t.Errorf("a removed printer is still on the print: %v", *print.PrinterID)
	}
}

func TestOrderingAgainCopiesThePrint(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user, stranger := client.Create(factories.User), client.Create(factories.User)
	print := upload(t, client, &user)
	client.ActingAs(&user).Post(path(print, "/submission"), submission(7))

	client.ActingAs(&stranger).Post(path(print, "/reorder"), nil).AssertNotFound()
	client.ActingAs(&user).Post(path(print, "/reorder"), nil)
	copied, err := model.Query[models.Print]().WhereEq("user_id", user.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if copied.ID == print.ID || copied.Status != models.PrintDraft || copied.Quantity != 2 || copied.PriceRappen != nil {
		t.Fatalf("unexpected copy %+v", copied)
	}

	client.ActingAs(&user).Delete(path(copied, ""))
	client.ActingAs(&user).Get(path(print, "/mesh")).AssertOK()
}

func TestUploadingAnSTLFile(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user := client.Create(factories.User)

	const facet = "facet normal 0 0 0\nouter loop\nvertex %s\nvertex %s\nvertex %s\nendloop\nendfacet\n"
	content := "solid tetra\n" +
		fmt.Sprintf(facet, "0 0 0", "0 60 0", "60 0 0") + fmt.Sprintf(facet, "0 0 0", "60 0 0", "0 0 60") +
		fmt.Sprintf(facet, "0 0 0", "0 0 60", "0 60 0") + fmt.Sprintf(facet, "60 0 0", "0 60 0", "0 0 60") + "endsolid\n"
	client.ActingAs(&user).Upload("/prints", nil, webtest.File{Field: "file", Name: "Tetra.STL", Content: []byte(content)})
	print, err := model.Query[models.Print]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if print.Title != "Tetra" || print.Geometry == nil || int(math.Round(print.Geometry.V.Volume)) != 36000 {
		t.Fatalf("unexpected print %+v", print)
	}

	client.ActingAs(&user).Get(path(print, "/mesh")).AssertOK()
	client.ActingAs(&user).Get(path(print, "/file")).AssertOK().AssertHeader("Content-Disposition", fmt.Sprintf("attachment; filename=\"print-%d.stl\"", print.ID))
	client.ActingAs(&user).Post(path(print, "/submission"), submission(7)).AssertRedirect(path(print, ""))
	client.Refresh(&print)
	if print.EstimateRappen == nil {
		t.Fatal("the print has no estimate")
	}
}
