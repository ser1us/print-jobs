package models

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/pricing"
	"app/services"
	"app/spoolman"
)

type PrintStatus string

const (
	PrintDraft     PrintStatus = "draft"
	PrintSubmitted PrintStatus = "submitted"
	// PrintQuoted waits for the customer to accept the price.
	PrintQuoted    PrintStatus = "quoted"
	PrintAccepted  PrintStatus = "accepted"
	PrintPrinting  PrintStatus = "printing"
	PrintDone      PrintStatus = "done"
	PrintCollected PrintStatus = "collected"
	PrintDeclined  PrintStatus = "declined"
)

// ReviewStatuses are the statuses an admin may give a submitted print.
var ReviewStatuses = []PrintStatus{PrintSubmitted, PrintQuoted, PrintAccepted, PrintPrinting, PrintDone, PrintCollected, PrintDeclined}

// QueuedStatuses are the statuses of prints that still need their filament.
var QueuedStatuses = []PrintStatus{PrintSubmitted, PrintQuoted, PrintAccepted, PrintPrinting}

func (s PrintStatus) NeedsPrice() bool {
	return s != PrintDraft && s != PrintSubmitted && s != PrintDeclined
}

type Print struct {
	model.Model

	ID        int64                     `json:"id"`
	UserID    int64                     `json:"-"`
	Title     string                    `json:"title"`
	Status    PrintStatus               `json:"status"`
	SourceURL *string                   `json:"source_url"`
	ImageURL  *string                   `json:"image_url"`
	FilePath  *string                   `json:"-"`
	MeshPath  *string                   `json:"-"`
	Geometry  *db.JSON[PrintGeometry]   `json:"geometry"`
	Quantity  int                       `json:"quantity"`
	Notes     *string                   `json:"notes"`
	Filaments *db.JSON[[]PrintFilament] `json:"filaments"`
	// ColorWishes holds a colour like #1e90ff for each slot when the customer left the filaments to
	// the admins, or nil. Filaments is only a suggestion then.
	ColorWishes *db.JSON[[]string] `json:"color_wishes"`
	// RequestedFilaments holds what the customer picked when an admin prints with something else.
	RequestedFilaments *db.JSON[[]PrintFilament] `json:"requested_filaments"`
	PrinterID          *int64                    `json:"printer_id"`
	EstimateRappen     *int64                    `json:"estimate_rappen"`
	// PriceRappen is all that the customer pays, with the delivery.
	PriceRappen    *int64  `json:"price_rappen"`
	DeliveryRappen *int64  `json:"delivery_rappen"`
	DeclineReason  *string `json:"decline_reason"`
	// NeededBy is the customer's wish, and doesn't change the order of the queue.
	NeededBy *date.Date `json:"needed_by"`
	// QuoteRequested means that the customer wants to accept the price before anything is printed.
	QuoteRequested bool `json:"quote_requested"`
	// QuoteAcceptedRappen is the price that the customer accepted.
	QuoteAcceptedRappen *int64 `json:"quote_accepted_rappen"`
	// QuoteDeclined tells a print that the customer turned down from one that an admin declined.
	QuoteDeclined bool `json:"quote_declined"`
	// DeliveryAddress is nil when the customer picks the print up.
	DeliveryAddress *db.JSON[PrintAddress] `json:"delivery_address"`
	BillingAddress  *db.JSON[PrintAddress] `json:"billing_address"`
	// TrackingCode is Swiss Post's number of the parcel.
	TrackingCode      *string    `json:"tracking_code"`
	SubmittedAt       *time.Time `json:"submitted_at"`
	PaidAt            *time.Time `json:"paid_at"`
	PaymentRemindedAt *time.Time `json:"-"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	User          *User     `json:"user,omitzero" model:"belongs_to"`
	Comments      []Comment `json:"-" model:"has_many"`
	CommentsCount *int      `json:"comments_count,omitzero" model:"count"`
}

// PrintGeometry describes one copy, in millimetres.
type PrintGeometry struct {
	Volume        float64    `json:"volume"`
	Area          float64    `json:"area"`
	Size          [3]float64 `json:"size"`
	SlicedGrams   float64    `json:"sliced_grams"`
	SlicedSeconds float64    `json:"sliced_seconds"`
	// Largest is the biggest single object, and Size is everything together.
	Largest [3]float64  `json:"largest"`
	Slots   []PrintSlot `json:"slots"`
}

// PrintSlot is one colour of the model. The mesh file holds the slots' triangles in this order.
type PrintSlot struct {
	Color     string  `json:"color"`
	Triangles int     `json:"triangles"`
	Share     float64 `json:"share"`
}

// PrintFilament is a copy of the filament as it was in Spoolman when it was picked.
type PrintFilament struct {
	// ID is negative for a filament that isn't in Spoolman.
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Vendor   string   `json:"vendor"`
	Material string   `json:"material"`
	Colors   []string `json:"colors"`
	Grams    float64  `json:"grams"`
}

// OwnFilament describes a filament that isn't in Spoolman. The same description gets the same ID.
func OwnFilament(name, material, color string) PrintFilament {
	hash := fnv.New32a()
	fmt.Fprintf(hash, "%s\n%s\n%s", strings.ToLower(name), strings.ToLower(material), color)

	return PrintFilament{ID: -1 - int64(hash.Sum32()), Name: name, Material: material, Colors: []string{color}}
}

// ReplaceFilament changes the filament of one slot, and remembers what the customer picked.
func (p *Print) ReplaceFilament(slot int, filament PrintFilament) {
	requested := p.RequestedFilaments
	if requested == nil {
		requested = p.Filaments
	}
	filaments := slices.Clone(p.Filaments.V)
	filaments[slot] = filament
	p.Filaments = &db.JSON[[]PrintFilament]{V: filaments}

	p.RequestedFilaments = nil
	same := slices.EqualFunc(requested.V, filaments, func(a, b PrintFilament) bool { return a.ID == b.ID })
	if p.ColorWishes == nil && !same {
		p.RequestedFilaments = requested
	}
}

// MoveTo changes the status, keeping a decline reason only while the print is declined. A print
// that needs the customer's answer to its price becomes a quote first, so set the price before.
func (p *Print) MoveTo(status PrintStatus, reason *string) {
	if status.NeedsPrice() && p.needsAnswer() {
		status = PrintQuoted
	}
	p.Status = status
	p.QuoteDeclined = p.QuoteDeclined && status == PrintDeclined
	p.DeclineReason = nil
	if status == PrintDeclined {
		p.DeclineReason = reason
	}
}

// needsAnswer reports whether the customer has to accept the price. An admin can still move a
// quote on without it, for example when the customer agreed in person.
func (p *Print) needsAnswer() bool {
	if p.PriceRappen != nil && p.QuoteAcceptedRappen != nil && *p.PriceRappen <= *p.QuoteAcceptedRappen {
		return false
	}
	switch p.Status {
	case PrintSubmitted, PrintDeclined:
		return p.QuoteRequested
	case PrintAccepted:
		return p.QuoteAcceptedRappen != nil
	default:
		return false
	}
}

// SetPrice takes the price of the print and of its delivery in francs. Prints that are picked up
// have no delivery to pay.
func (p *Print) SetPrice(price float64, delivery *float64) {
	p.PriceRappen = new(int64(math.Round(price * 100)))
	p.DeliveryRappen = nil
	if delivery != nil && p.DeliveryAddress != nil {
		p.DeliveryRappen = new(int64(math.Round(*delivery * 100)))
		*p.PriceRappen += *p.DeliveryRappen
	}
}

// Track takes a tracking number as it's printed on the label, like 99.00.123456.12345678.
func (p *Print) Track(code string) {
	p.TrackingCode = nil
	if code = strings.NewReplacer(".", "", " ", "").Replace(code); code != "" && p.DeliveryAddress != nil {
		p.TrackingCode = &code
	}
}

// AwaitsPayment reports whether the print is finished, but not paid.
func (p *Print) AwaitsPayment() bool {
	return (p.Status == PrintDone || p.Status == PrintCollected) && p.PriceRappen != nil && *p.PriceRappen > 0 && p.PaidAt == nil
}

// UnpaidPrints finds the prints that are finished, but not paid.
func UnpaidPrints() *model.Builder[Print] {
	return model.Query[Print]().WhereIn("status", []PrintStatus{PrintDone, PrintCollected}).
		Where("price_rappen", ">", 0).WhereNull("paid_at")
}

func ViewPrint(print *Print) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == print.UserID || (print.Status != PrintDraft && IsAdmin(ctx, user)) {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func EditPrint(print *Print) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != print.UserID {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(print.Status == PrintDraft)
	}
}

// DeletePrint lets customers take a print back until its price is agreed.
func DeletePrint(print *Print) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != print.UserID {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(print.PaidAt == nil && (!print.Status.NeedsPrice() || print.Status == PrintQuoted))
	}
}

func ReviewPrint(print *Print) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if print.Status == PrintDraft || !IsAdmin(ctx, user) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func AnswerQuote(print *Print) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != print.UserID {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(print.Status == PrintQuoted)
	}
}

func ReorderPrint(print *Print) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != print.UserID {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(print.Status != PrintDraft)
	}
}

// Slots returns the colours that each need a filament. There is always at least one.
func (p *Print) Slots() []PrintSlot {
	if p.Geometry == nil || len(p.Geometry.V.Slots) == 0 {
		return []PrintSlot{{Share: 1}}
	}

	return p.Geometry.V.Slots
}

// LargestSize is the size a printer has to fit, or nil when there is no file to measure.
func (p *Print) LargestSize() *[3]float64 {
	if p.Geometry == nil {
		return nil
	}
	if p.Geometry.V.Largest == [3]float64{} {
		return &p.Geometry.V.Size
	}

	return &p.Geometry.V.Largest
}

// Estimate prices one copy made entirely of the given filament, or returns nil when there is
// no file to measure.
func (p *Print) Estimate(ctx context.Context, filament spoolman.Filament) *pricing.Estimate {
	if p.Geometry == nil {
		return nil
	}

	geometry := p.Geometry.V
	grams := geometry.SlicedGrams
	if grams <= 0 {
		grams = pricing.Grams(geometry.Volume, geometry.Area, filament.Density)
	}
	estimate := services.From(ctx).Rates.Estimate(grams, geometry.SlicedSeconds/3600, filament.PricePerKg)

	return &estimate
}
