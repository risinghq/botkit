package typst

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

const fontsDir = "fonts"

// fonts is Inter 4.1 from https://github.com/rsms/inter in the weights 400, 500 and
// 600, with its license. Typst cannot vary the weight of the single variable file.
//
//go:embed fonts
var fonts embed.FS

// WithFonts returns a Runner that also draws with Inter and with the fonts of the
// machine. Typst brings no sans-serif font and no emoji.
func (r *Runner) WithFonts() *Runner {
	wider := *r
	wider.fonts = true

	return &wider
}

// fontArgs tells typst which fonts it may use, and puts Inter in dir when it needs it.
func (r *Runner) fontArgs(dir string) ([]string, error) {
	if !r.fonts {
		return []string{"--ignore-system-fonts"}, nil
	}

	err := os.CopyFS(dir, fonts)
	if err != nil {
		return nil, fmt.Errorf("write fonts: %w", err)
	}

	return []string{"--font-path", filepath.Join(dir, fontsDir)}, nil
}
