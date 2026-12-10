package pdf

import (
	_ "embed"
	"fmt"
	"os"
)

// Fonts holds the regular and bold TrueType files the PDF is drawn with.
type Fonts struct {
	Name    string
	Regular []byte
	Bold    []byte
}

// ArialRegular and ArialBold are where Debian and Ubuntu's ttf-mscorefonts
// package installs Arial, the font the hand-made reports used.
const (
	ArialRegular = "/usr/share/fonts/truetype/msttcorefonts/Arial.ttf"
	ArialBold    = "/usr/share/fonts/truetype/msttcorefonts/Arial_Bold.ttf"
)

// Liberation Sans has the same character widths as Arial and its license
// (SIL OFL 1.1, in fonts/LICENSE) allows shipping it inside the binary
// (202611292324-draw-the-pdf-with-go-pdf-fpdf).
var (
	//go:embed fonts/LiberationSans-Regular.ttf
	liberationRegular []byte
	//go:embed fonts/LiberationSans-Bold.ttf
	liberationBold []byte
)

// EmbeddedFonts returns Liberation Sans, built into the binary.
func EmbeddedFonts() Fonts {
	return Fonts{Name: "Liberation Sans", Regular: liberationRegular, Bold: liberationBold}
}

// LoadFonts reads a regular and a bold TrueType file from disk.
func LoadFonts(name, regularPath, boldPath string) (Fonts, error) {
	regular, err := os.ReadFile(regularPath)
	if err != nil {
		return Fonts{}, fmt.Errorf("font %s: %w", name, err)
	}
	bold, err := os.ReadFile(boldPath)
	if err != nil {
		return Fonts{}, fmt.Errorf("font %s: %w", name, err)
	}
	return Fonts{Name: name, Regular: regular, Bold: bold}, nil
}

// ArialOrEmbedded returns Arial when it's installed, and Liberation Sans otherwise.
func ArialOrEmbedded() Fonts {
	if fonts, err := LoadFonts("Arial", ArialRegular, ArialBold); err == nil {
		return fonts
	}
	return EmbeddedFonts()
}
