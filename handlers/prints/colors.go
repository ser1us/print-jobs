package prints

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

const maxEarlierColors = 12

// earlierColor is a colour that the customer already got, to pick it again.
type earlierColor struct {
	Color string `json:"color"`
	Name  string `json:"name"`
	Print string `json:"print"`
}

// earlierColors returns what the latest prints of the user were really made of, newest first.
func earlierColors(ctx context.Context, userID int64) ([]earlierColor, error) {
	prints, err := model.Query[models.Print]().WhereEq("user_id", userID).
		WhereIn("status", []models.PrintStatus{models.PrintPrinting, models.PrintDone, models.PrintCollected}).
		OrderByDesc("submitted_at").OrderByDesc("id").Limit(50).Get(ctx)
	if err != nil {
		return nil, err
	}

	colors := []earlierColor{}
	seen := map[string]bool{}
	for _, print := range prints {
		if print.Filaments == nil {
			continue
		}
		for _, filament := range print.Filaments.V {
			if len(filament.Colors) != 1 {
				continue
			}
			color := strings.ToLower(filament.Colors[0])
			if seen[color] {
				continue
			}
			seen[color] = true
			colors = append(colors, earlierColor{Color: color, Name: filament.Name, Print: print.Title})
			if len(colors) == maxEarlierColors {
				return colors, nil
			}
		}
	}

	return colors, nil
}
