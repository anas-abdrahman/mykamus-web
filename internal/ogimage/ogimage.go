// Package ogimage draws the picture shown when a word is shared (WhatsApp, Telegram, X, Facebook ...), with the same
// fonts as the website. Arabic is shaped with HarfBuzz rules, so letters join as they should.
package ogimage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"mykamus/internal/dictionary"
)

// Size of every picture.
const (
	Width  = 1200
	Height = 630
)

// kept is how many finished word pictures stay in memory.
const kept = 1500

var (
	navy = color.NRGBA{0x0B, 0x2A, 0x55, 0xFF}
	blue = color.NRGBA{0x12, 0x65, 0xC8, 0xFF}
)

// Drawer draws and remembers pictures. It is safe for use by many requests.
type Drawer struct {
	mu     sync.Mutex // fonts and the shaper keep caches of their own
	shaper shaping.HarfbuzzShaper

	amiri, medium, semibold, bold *font.Face
	logo                          image.Image

	words map[string][]byte
	site  []byte
}

// New loads the fonts and the logo from the public directory.
func New(public string) (*Drawer, error) {
	drawer := &Drawer{words: map[string][]byte{}}
	for name, face := range map[string]**font.Face{
		"amiri_regular":    &drawer.amiri,
		"poppins_medium":   &drawer.medium,
		"poppins_semibold": &drawer.semibold,
		"poppins_bold":     &drawer.bold,
	} {
		data, err := os.ReadFile(filepath.Join(public, "fonts", name+".ttf"))
		if err != nil {
			return nil, err
		}
		if *face, err = font.ParseTTF(bytes.NewReader(data)); err != nil {
			return nil, fmt.Errorf("font %s: %w", name, err)
		}
	}

	file, err := os.Open(filepath.Join(public, "img", "logo.jpg"))
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	drawer.logo, err = jpeg.Decode(file)
	return drawer, err
}

// ForEntry is the card of one word.
func (d *Drawer) ForEntry(entry *dictionary.Entry) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// The words are part of the key, so a corrected entry gets a new picture.
	key := entry.Slug + "|" + entry.Title() + "|" + entry.Malay + "|" + entry.English
	if picture, ok := d.words[key]; ok {
		return picture, nil
	}

	card := d.frame()
	title := shorten(entry.Title(), 60)
	// Longer words get a smaller size so they stay inside the card.
	size := 60.0
	switch length := utf8.RuneCountInString(title); {
	case length <= 12:
		size = 150
	case length <= 22:
		size = 110
	case length <= 34:
		size = 80
	}
	d.text(card, title, d.amiri, size, 600, 320, middle, navy, 0)
	fill(card, image.Rect(150, 372, 1050, 374), color.NRGBA{blue.R, blue.G, blue.B, 0x40})
	d.text(card, "MELAYU", d.semibold, 20, 170, 430, start, blue, 2)
	d.text(card, shorten(entry.Malay, 52), d.semibold, 42, 170, 480, start, navy, 0)
	d.text(card, "ENGLISH", d.semibold, 20, 170, 532, start, blue, 2)
	d.text(card, shorten(entry.English, 52), d.medium, 42, 170, 582, start, navy, 0)

	picture, err := encode(card)
	if err != nil {
		return nil, err
	}
	if len(d.words) >= kept {
		clear(d.words)
	}
	d.words[key] = picture
	return picture, nil
}

// ForSite is the card of the home page and any page without a word of its own.
func (d *Drawer) ForSite() ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.site != nil {
		return d.site, nil
	}

	card := d.frame()
	d.text(card, "قاموس", d.amiri, 170, 600, 285, middle, navy, 0)
	d.text(card, "Arabic · Malay · English dictionary", d.bold, 52, 600, 410, middle, navy, 0)
	d.text(card, "More than 79,000 entries · Free API for developers", d.medium, 30, 600, 472, middle, blue, 0)

	var err error
	d.site, err = encode(card)
	return d.site, err
}

// frame is the look shared by every card: sky gradient, soft waves, the logo and the name.
func (d *Drawer) frame() *image.RGBA {
	card := image.NewRGBA(image.Rect(0, 0, Width, Height))

	stops := []struct {
		at     float64
		colour [3]float64
	}{{0, [3]float64{0xD9, 0xED, 0xFF}}, {0.45, [3]float64{0xF7, 0xFA, 0xFF}}, {1, [3]float64{0xAE, 0xCD, 0xF0}}}
	for y := range Height {
		at := float64(y) / float64(Height-1)
		from, to := stops[0], stops[1]
		if at > to.at {
			from, to = stops[1], stops[2]
		}
		mix := (at - from.at) / (to.at - from.at)
		channel := func(i int) uint8 { return uint8(from.colour[i] + (to.colour[i]-from.colour[i])*mix) }
		fill(card, image.Rect(0, y, Width, y+1), color.NRGBA{channel(0), channel(1), channel(2), 0xFF})
	}

	wave := func(colour color.NRGBA, left float32, curve1, curve2 [6]float32) {
		path := vector.NewRasterizer(Width, Height)
		path.MoveTo(0, left)
		path.CubeTo(curve1[0], curve1[1], curve1[2], curve1[3], curve1[4], curve1[5])
		path.CubeTo(curve2[0], curve2[1], curve2[2], curve2[3], curve2[4], curve2[5])
		path.LineTo(Width, Height)
		path.LineTo(0, Height)
		path.ClosePath()
		path.Draw(card, card.Bounds(), image.NewUniform(colour), image.Point{})
	}
	wave(color.NRGBA{0x38, 0xA6, 0xE8, 0x29}, 470,
		[6]float32{240, 400, 420, 520, 640, 470}, [6]float32{860, 420, 1020, 360, 1200, 400})
	wave(color.NRGBA{blue.R, blue.G, blue.B, 0x38}, 540,
		[6]float32{260, 490, 460, 580, 700, 540}, [6]float32{900, 506, 1060, 470, 1200, 490})

	d.drawLogo(card, image.Rect(64, 52, 140, 128), 20)
	d.text(card, "MyKamus", d.bold, 40, 160, 104, start, navy, 0)
	d.text(card, "ARAB · MELAYU · ENGLISH", d.semibold, 22, 1136, 104, end, blue, 1)
	return card
}

func (d *Drawer) drawLogo(card *image.RGBA, box image.Rectangle, radius float32) {
	width, height := box.Dx(), box.Dy()
	scaled := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), d.logo, d.logo.Bounds(), draw.Src, nil)

	w, h := float32(width), float32(height)
	corners := vector.NewRasterizer(width, height)
	corners.MoveTo(radius, 0)
	corners.LineTo(w-radius, 0)
	corners.QuadTo(w, 0, w, radius)
	corners.LineTo(w, h-radius)
	corners.QuadTo(w, h, w-radius, h)
	corners.LineTo(radius, h)
	corners.QuadTo(0, h, 0, h-radius)
	corners.LineTo(0, radius)
	corners.QuadTo(0, 0, radius, 0)
	corners.ClosePath()
	mask := image.NewAlpha(scaled.Bounds())
	corners.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})

	draw.DrawMask(card, box, scaled, image.Point{}, mask, image.Point{}, draw.Over)
}

type anchor int

const (
	start anchor = iota
	middle
	end
)

// text writes one line with its baseline at y. A line wider than the card is made smaller.
func (d *Drawer) text(card *image.RGBA, text string, face *font.Face, size, x, y float64, at anchor, colour color.NRGBA, spacing float64) {
	runes := []rune(text)
	if len(runes) == 0 {
		return
	}
	input := shaping.Input{
		Text: runes, RunEnd: len(runes), Face: face,
		Direction: di.DirectionLTR, Script: language.Latin, Language: language.NewLanguage("en"),
	}
	if dictionary.IsArabic(text) {
		input.Direction, input.Script, input.Language = di.DirectionRTL, language.Arabic, language.NewLanguage("ar")
	}

	shape := func() (shaping.Output, float64) {
		input.Size = fixed.Int26_6(size * 64)
		line := d.shaper.Shape(input)
		return line, float64(line.Advance)/64 + spacing*float64(len(line.Glyphs))
	}
	line, width := shape()
	if most := float64(Width - 140); width > most {
		size *= most / width
		line, width = shape()
	}

	switch at {
	case middle:
		x -= width / 2
	case end:
		x -= width
	}

	scale := float32(size) / float32(face.Upem())
	path := vector.NewRasterizer(Width, Height)
	for _, glyph := range line.Glyphs {
		if outline, ok := face.GlyphData(glyph.GlyphID).(font.GlyphOutline); ok {
			originX := float32(x + float64(glyph.XOffset)/64)
			originY := float32(y - float64(glyph.YOffset)/64)
			point := func(p opentype.SegmentPoint) (float32, float32) {
				return originX + p.X*scale, originY - p.Y*scale
			}
			for i, segment := range outline.Segments {
				switch segment.Op {
				case opentype.SegmentOpMoveTo:
					if i > 0 {
						path.ClosePath()
					}
					path.MoveTo(point(segment.Args[0]))
				case opentype.SegmentOpLineTo:
					path.LineTo(point(segment.Args[0]))
				case opentype.SegmentOpQuadTo:
					ax, ay := point(segment.Args[0])
					bx, by := point(segment.Args[1])
					path.QuadTo(ax, ay, bx, by)
				case opentype.SegmentOpCubeTo:
					ax, ay := point(segment.Args[0])
					bx, by := point(segment.Args[1])
					cx, cy := point(segment.Args[2])
					path.CubeTo(ax, ay, bx, by, cx, cy)
				}
			}
			path.ClosePath()
		}
		x += float64(glyph.Advance)/64 + spacing
	}
	path.Draw(card, card.Bounds(), image.NewUniform(colour), image.Point{})
}

func fill(card *image.RGBA, box image.Rectangle, colour color.NRGBA) {
	draw.Draw(card, box, image.NewUniform(colour), image.Point{}, draw.Over)
}

// shorten keeps at most this many characters, ending in an ellipsis when the text was cut.
func shorten(text string, most int) string {
	runes := []rune(text)
	if len(runes) <= most {
		return text
	}
	return strings.TrimRight(string(runes[:most-1]), ", ;") + "…"
}

func encode(card image.Image) ([]byte, error) {
	var buffer bytes.Buffer
	err := png.Encode(&buffer, card)
	return buffer.Bytes(), err
}
