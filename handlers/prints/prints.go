package prints

import (
	"cmp"
	"context"
	"log/slog"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/pushsubscriptions"
	"app/models"
	"app/pricing"
	"app/printables"
	"app/services"
	"app/spoolman"
)

type NewPrint struct {
	Title     string      `json:"title"`
	SourceURL *string     `json:"source_url"`
	File      *web.Upload `json:"file"`
}

func (f *NewPrint) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.SourceURL, rule.URLSchemes("https"), rule.Max(2000)),
	)
}

type filamentOption struct {
	spoolman.Filament
	// Queued is what every print that isn't finished yet needs together.
	Queued   float64           `json:"queued"`
	Estimate *pricing.Estimate `json:"estimate"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if models.IsAdmin(r, user) {
		return board(r, user)
	}

	prints, err := model.Query[models.Print]().WithCount("comments").WhereEq("user_id", user.ID).OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unread, err := unreadComments(r, user)
	if err != nil {
		return web.Fail(err)
	}
	everyone, err := printsAhead(r)
	if err != nil {
		return web.Fail(err)
	}
	ahead := map[int64]int{}
	for _, print := range prints {
		if count, ok := everyone[print.ID]; ok {
			ahead[print.ID] = count
		}
	}

	push, err := pushsubscriptions.SettingsFor(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Prints/Index", inertia.Props{"prints": prints, "unread": unread, "ahead": ahead, "push": push})
}

func board(r *web.Request, user *models.User) *web.Response {
	prints, err := model.Query[models.Print]().With("user").WithCount("comments").
		WhereNotIn("status", []models.PrintStatus{models.PrintDraft, models.PrintCollected}).
		OrderBy("submitted_at").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	unpaid, err := model.Query[models.Print]().With("user").WithCount("comments").
		WhereEq("status", models.PrintCollected).WhereNull("paid_at").
		OrderByDesc("updated_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	paid, summary, err := paidPrints(r)
	if err != nil {
		return web.Fail(err)
	}
	prints = slices.Concat(prints, unpaid, paid)
	drafts, err := model.Query[models.Print]().
		WhereEq("user_id", user.ID).WhereEq("status", models.PrintDraft).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := unreadComments(r, user)
	if err != nil {
		return web.Fail(err)
	}
	debts, err := actions.Debts(r)
	if err != nil {
		return web.Fail(err)
	}

	fees, err := models.DeliveryFees(r)
	if err != nil {
		return web.Fail(err)
	}

	push, err := pushsubscriptions.SettingsFor(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Prints/Board", inertia.Props{
		"deliveryFees": fees,
		"push":         push,
		"prints":       prints, "drafts": drafts, "printers": printers, "unread": unread, "debts": debts, "paid": summary, "stock": inertia.Defer(stock),
	})
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Prints/Create", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPrint]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil && form.SourceURL == nil {
		return web.Invalid("file", lang.Get(r, "Upload a 3MF or STL file, or paste a link."))
	}

	print := models.Print{
		UserID:    models.CurrentUser(r).ID,
		Title:     form.title(r),
		Status:    models.PrintDraft,
		SourceURL: form.SourceURL,
		Quantity:  1,
	}

	if form.File != nil {
		if err := actions.AttachModel(r, &print, form.File); err != nil {
			return web.Fail(err)
		}
	}
	if form.SourceURL != nil {
		addSourceDetails(r, &print, &form)
	}

	if err := model.Create(r, &print); err != nil {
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
	if err := model.Load(r, &print, "user"); err != nil {
		return web.Fail(err)
	}

	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}
	fees, err := models.DeliveryFees(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"print":        print,
		"deliveryFees": fees,
		"filaments":    nil,
		"printers":     printers,
	}
	if print.AwaitsPayment() {
		props["twintPhone"] = services.From(r).TwintPhone
		props["bankAccount"] = services.From(r).BankAccount
	}
	if slices.Contains(models.QueuedStatuses, print.Status) {
		props["stock"] = inertia.Defer(stock)
		ahead, err := printsAhead(r)
		if err != nil {
			return web.Fail(err)
		}
		if count, ok := ahead[print.ID]; ok {
			props["ahead"] = count
		}
	}
	if print.Status != models.PrintDraft && print.Status != models.PrintDeclined && models.IsAdmin(r, models.CurrentUser(r)) {
		props["filaments"] = inertia.Defer(func(ctx context.Context) ([]filamentOption, error) {
			return options(ctx, &print)
		})
	}
	if print.Status != models.PrintDraft {
		if props["comments"], err = commentsOn(r, &print); err != nil {
			return web.Fail(err)
		}
		if props["push"], err = pushsubscriptions.SettingsFor(r, models.CurrentUser(r)); err != nil {
			return web.Fail(err)
		}
	}
	if print.Status == models.PrintDraft {
		if err := addAddresses(r, &print, props); err != nil {
			return web.Fail(err)
		}
		if props["filaments"], err = options(r, &print); err != nil {
			return web.Fail(err)
		}
		if props["earlierColors"], err = earlierColors(r, print.UserID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Prints/Show", props)
}

type shownComment struct {
	models.Comment
	Author string `json:"author"`
	// Staff marks what an admin wrote about somebody else's print.
	Staff bool `json:"staff"`
	Mine  bool `json:"mine"`
}

func commentsOn(ctx context.Context, print *models.Print) ([]shownComment, error) {
	comments, err := model.Query[models.Comment]().With("user").WhereEq("print_id", print.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	shown := make([]shownComment, len(comments))
	for i, comment := range comments {
		shown[i] = shownComment{
			Comment: comment,
			Author:  comment.User.Name,
			Staff:   comment.UserID != print.UserID,
			Mine:    comment.UserID == models.CurrentUser(ctx).ID,
		}
	}

	return shown, nil
}

// addAddresses offers the customer's addresses, with the ones of their last print chosen.
func addAddresses(ctx context.Context, print *models.Print, props inertia.Props) error {
	addresses, err := model.Query[models.Address]().WhereEq("user_id", print.UserID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	last, err := model.Query[models.Print]().WhereEq("user_id", print.UserID).WhereNotNull("submitted_at").
		OrderByDesc("submitted_at").OrderByDesc("id").Limit(1).Get(ctx)
	if err != nil {
		return err
	}

	props["addresses"] = addresses
	if len(last) > 0 {
		props["lastDelivery"] = last[0].DeliveryAddress
		props["lastBilling"] = last[0].BillingAddress
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeletePrint(&print)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &print); err != nil {
		return web.Fail(err)
	}

	for _, path := range []*string{print.FilePath, print.MeshPath} {
		if path == nil {
			continue
		}
		if err := storage.Delete(r, *path); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("home")
}

func (f *NewPrint) title(ctx context.Context) string {
	if f.Title != "" {
		return f.Title
	}
	if f.File != nil {
		name := []rune(strings.TrimSuffix(filepath.Base(f.File.Name), filepath.Ext(f.File.Name)))

		return cmp.Or(string(name[:min(len(name), 200)]), lang.Get(ctx, "Untitled"))
	}
	if link, err := url.Parse(*f.SourceURL); err == nil {
		return lang.Get(ctx, "Model from :site", "site", link.Hostname())
	}

	return lang.Get(ctx, "Untitled")
}

// addSourceDetails fills in the photo and name from Printables. The link works without them.
func addSourceDetails(ctx context.Context, print *models.Print, form *NewPrint) {
	id, ok := printables.ModelID(*form.SourceURL)
	if !ok {
		return
	}
	found, err := printables.Find(ctx, id)
	if err != nil {
		slog.WarnContext(ctx, "couldn't look up a Printables model", "id", id, "error", err)

		return
	}

	if found.ImageURL != "" {
		print.ImageURL = &found.ImageURL
	}
	if form.Title == "" && form.File == nil && found.Name != "" {
		name := []rune(found.Name)
		print.Title = string(name[:min(len(name), 200)])
	}
}

// options returns the filaments to pick from, or nil when Spoolman can't be reached.
func options(ctx context.Context, print *models.Print) ([]filamentOption, error) {
	filaments, err := services.From(ctx).Spoolman.Filaments(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't read filaments from Spoolman", "error", err)

		return nil, nil
	}
	queued, err := queuedGrams(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]filamentOption, len(filaments))
	for i, filament := range filaments {
		options[i] = filamentOption{Filament: filament, Queued: queued[filament.ID], Estimate: print.Estimate(ctx, filament)}
	}

	return options, nil
}
