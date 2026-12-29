package azumi

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"regexp"
	"strings"

	"github.com/risinghq/botkit/module"
)

const (
	// frontOpen and frontShipped are how many items of the roadmap the front page has.
	frontOpen    = 5
	frontShipped = 3
)

//go:embed front/page.html
var frontHTML string

//go:embed front/*.css front/*.svg front/*.webp front/*.woff2 front/fonts-OFL.txt
var frontFiles embed.FS

//nolint:gochecknoglobals // it is parsed once and never changes.
var frontPage = template.Must(template.New("front").Parse(frontHTML))

var link = regexp.MustCompile(`https?://[^\s<>"]*[^\s<>".,;:!?)]`)

// front is the page that anyone sees: what the bot is for, what it can do now and
// what gets built next.
type front struct {
	switches *module.Switches
	roadmap  roadmapStore
	// chipIn is what the operator says to someone who wants to help, or empty.
	chipIn string
	// url is where the web reaches the bot, or empty.
	url string
	log *slog.Logger
}

type frontView struct {
	URL     string
	Menu    []dish
	Open    []votedItem
	Shipped []string
	ChipIn  []words
}

// votedItem is an open item of the roadmap.
type votedItem struct {
	Title, Backing string
	// Share is its points in percent of those of the first item.
	Share int
}

// words are a part of a text, which is a link when it has an Address.
type words struct {
	Text, Address string
}

func (f front) module() *module.Front {
	files, err := fs.Sub(frontFiles, "front")
	if err != nil {
		panic(err) // the directory is a constant.
	}

	return &module.Front{
		Write: f.write, Files: files, Brand: &module.Brand{Name: "Azumi", Style: "brand.css", Mark: "mark.svg"},
	}
}

func (f front) write(ctx context.Context) ([]byte, error) {
	view := frontView{URL: f.url, Menu: f.menu(), ChipIn: linked(f.chipIn)}

	// The page is worth more without a roadmap than not at all.
	err := f.addRoadmap(ctx, &view)
	if err != nil {
		f.log.ErrorContext(ctx, "front page has no roadmap", "error", err)
	}

	var page bytes.Buffer

	err = frontPage.Execute(&page, view)
	if err != nil {
		return nil, fmt.Errorf("write the front page: %w", err)
	}

	return page.Bytes(), nil
}

func (f front) addRoadmap(ctx context.Context, view *frontView) error {
	if !f.switches.On(roadmapFeature) {
		return nil
	}

	wanted, err := f.roadmap.mostWanted(ctx, open, frontOpen)
	if err != nil {
		return err
	}

	finished, err := f.roadmap.lastSettled(ctx, shipped, frontShipped)
	if err != nil {
		return err
	}

	for _, one := range wanted {
		view.Open = append(view.Open, votedItem{
			Title: one.title, Backing: one.backing(), Share: one.points * 100 / max(1, wanted[0].points),
		})
	}

	for _, one := range finished {
		view.Shipped = append(view.Shipped, one.title)
	}

	return nil
}

// linked splits text at its links.
func linked(text string) []words {
	var parts []words

	for text != "" {
		found := link.FindStringIndex(text)
		if found == nil {
			return append(parts, words{Text: text})
		}

		if found[0] > 0 {
			parts = append(parts, words{Text: text[:found[0]]})
		}

		address := text[found[0]:found[1]]
		_, short, _ := strings.Cut(address, "://")
		parts = append(parts, words{Text: short, Address: address})
		text = text[found[1]:]
	}

	return parts
}
