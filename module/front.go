package module

import (
	"context"
	"io/fs"
)

// Front is the page that anyone sees at the address of the website. The bot
// designs it as a whole, and can give the sign-in and the dashboard the same look.
type Front struct {
	// Write returns the page as HTML. The website keeps it for some minutes, and lets
	// it neither run a script nor load from elsewhere.
	Write func(ctx context.Context) ([]byte, error)
	// Files are what the page loads, such as a font. They are at /front/.
	Files fs.FS
	// Brand is the look of the sign-in and the dashboard. Without it they have that of
	// the library.
	Brand *Brand
}

// Brand gives the website of the operator the look of the front page.
type Brand struct {
	// Name is what people call the bot.
	Name string
	// Style and Mark are names in the Files of the front page: a stylesheet, and a
	// square picture. The stylesheet comes after that of the website, and sets its
	// variables.
	Style, Mark string
}

func (a *assembly) addFront(built *Module) {
	if built.Front == nil {
		return
	}

	if a.front != nil {
		panic("module: two modules have a front page")
	}

	a.front = built.Front
}
