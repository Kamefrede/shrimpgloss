package terminal

import (
	"bytes"
	"embed"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed fonts/*.ttf fonts/COPYING
var fontFiles embed.FS

func defaultFaces(size float64) (faces, error) {
	regular, err := loadFace("fonts/TerminusTTF-4.49.3.ttf", size)
	if err != nil {
		return faces{}, err
	}
	bold, err := loadFace("fonts/TerminusTTF-Bold-4.49.3.ttf", size)
	if err != nil {
		return faces{}, err
	}
	italic, err := loadFace("fonts/TerminusTTF-Italic-4.49.3.ttf", size)
	if err != nil {
		return faces{}, err
	}
	boldItalic, err := loadFace("fonts/TerminusTTF-Bold-Italic-4.49.3.ttf", size)
	if err != nil {
		return faces{}, err
	}
	return faces{
		regular:    regular,
		bold:       bold,
		italic:     italic,
		boldItalic: boldItalic,
	}, nil
}

func loadFace(path string, size float64) (*text.GoTextFace, error) {
	fontData, err := fontFiles.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading embedded font %s: %w", path, err)
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(fontData))
	if err != nil {
		return nil, fmt.Errorf("parsing embedded font %s: %w", path, err)
	}
	return &text.GoTextFace{
		Source: source,
		Size:   size,
	}, nil
}
