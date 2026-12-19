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

	"app/modules/dictionary"
	"app/modules/linguistics/arabic"
)

// Size of every picture.
const (
	Width  = 1200
	Height = 630
)

// kept is how many finished word pictures stay in memory.
const kept = 1500

// Where and how big things are drawn, in pixels. A text is placed by its baseline.
const (
	// textMargin is kept free at each side of a line; a line that would not fit is made smaller.
	textMargin = 70
	centerX    = Width / 2

	// The frame every card shares: the logo, the name and the languages.
	logoLeft, logoTop, logoSize = 64, 52, 76
	logoCornerRadius            = 20
	brandLeft, brandBaseline    = 160, 104
	brandSize                   = 40
	languagesRight              = 1136
	languagesSize               = 22
	languagesSpacing            = 1

	// The card of a word: its title, a rule, then its Malay and English meanings.
	titleBaseline        = 320
	titleLongest         = 60
	titleSmallestSize    = 60.0
	ruleLeft, ruleRight  = 150, 1050
	ruleTop, ruleBottom  = 372, 374
	ruleOpacity          = 0x40
	meaningsLeft         = 170
	labelSize            = 20
	labelSpacing         = 2
	meaningSize          = 42
	meaningLongest       = 52
	malayLabelBaseline   = 430
	malayBaseline        = 480
	englishLabelBaseline = 532
	englishBaseline      = 582
	siteTitleSize        = 170
	siteTitleBaseline    = 285
	siteSubtitleSize     = 52
	siteSubtitleBaseline = 410
	siteDetailsSize      = 30
	siteDetailsBaseline  = 472
	entriesPerStep       = 1000
)

// titleSizes make the title of a longer word smaller, so it stays inside the card: a title of at most this many
// letters is drawn at this size.
var titleSizes = []struct {
	letters int
	size    float64
}{{letters: 12, size: 150}, {letters: 22, size: 110}, {letters: 34, size: 80}}

// What the cards say besides a word. siteTitle is "dictionary" in Arabic.
var siteTitle = string([]rune{arabic.Qaf, arabic.Alif, arabic.Mim, arabic.Waw, arabic.Sin})

const (
	brandName    = "MyKamus"
	languages    = "ARAB · MELAYU · ENGLISH"
	malayLabel   = "MELAYU"
	englishLabel = "ENGLISH"
	siteSubtitle = "Arabic · Malay · English dictionary"
)

var (
	navy      = color.NRGBA{R: 0x0B, G: 0x2A, B: 0x55, A: 0xFF}
	blue      = color.NRGBA{R: 0x12, G: 0x65, B: 0xC8, A: 0xFF}
	lightRule = color.NRGBA{R: blue.R, G: blue.G, B: blue.B, A: ruleOpacity}
)

// Drawer draws and remembers pictures. It is safe for use by many requests.
type Drawer struct {
	lock   sync.Mutex // fonts and the shaper keep caches of their own
	shaper shaping.HarfbuzzShaper

	amiri, medium, semibold, bold *font.Face
	logo                          image.Image

	words map[string][]byte
	// site is the picture of the site, drawn for the entries it boasted of: siteEntries, in thousands.
	site        []byte
	siteEntries int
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
func (drawer *Drawer) ForEntry(entry *dictionary.Entry) ([]byte, error) {
	drawer.lock.Lock()
	defer drawer.lock.Unlock()

	// The words are part of the key, so a corrected entry gets a new picture.
	key := entry.Slug + "|" + entry.Title() + "|" + entry.Malay + "|" + entry.English
	if picture, ok := drawer.words[key]; ok {
		return picture, nil
	}

	card := drawer.frame()
	title := shorten(entry.Title(), titleLongest)
	drawer.text(card, title, drawer.amiri, titleSizeOf(title), centerX, titleBaseline, middle, navy, 0)
	fill(card, image.Rect(ruleLeft, ruleTop, ruleRight, ruleBottom), lightRule)
	drawer.text(card, malayLabel, drawer.semibold, labelSize, meaningsLeft, malayLabelBaseline, start, blue, labelSpacing)
	drawer.text(card, shorten(entry.Malay, meaningLongest), drawer.semibold, meaningSize, meaningsLeft, malayBaseline, start, navy, 0)
	drawer.text(card, englishLabel, drawer.semibold, labelSize, meaningsLeft, englishLabelBaseline, start, blue, labelSpacing)
	drawer.text(card, shorten(entry.English, meaningLongest), drawer.medium, meaningSize, meaningsLeft, englishBaseline, start, navy, 0)

	picture, err := encode(card)
	if err != nil {
		return nil, err
	}
	if len(drawer.words) >= kept {
		clear(drawer.words)
	}
	drawer.words[key] = picture
	return picture, nil
}

// titleSizeOf is the size a title is drawn at: smaller the longer it is.
func titleSizeOf(title string) float64 {
	length := utf8.RuneCountInString(title)
	for _, step := range titleSizes {
		if length <= step.letters {
			return step.size
		}
	}
	return titleSmallestSize
}

// ForSite is the card of the home page and any page without a word of its own. It says how many entries the
// dictionary has, rounded down to the thousand, so the card is drawn again only when that changes.
func (drawer *Drawer) ForSite(entryCount int) ([]byte, error) {
	drawer.lock.Lock()
	defer drawer.lock.Unlock()
	thousands := entryCount / entriesPerStep
	if drawer.site != nil && drawer.siteEntries == thousands {
		return drawer.site, nil
	}

	details := "Free API for developers"
	if thousands > 0 {
		details = fmt.Sprintf("More than %d,000 entries · %s", thousands, details)
	}
	card := drawer.frame()
	drawer.text(card, siteTitle, drawer.amiri, siteTitleSize, centerX, siteTitleBaseline, middle, navy, 0)
	drawer.text(card, siteSubtitle, drawer.bold, siteSubtitleSize, centerX, siteSubtitleBaseline, middle, navy, 0)
	drawer.text(card, details, drawer.medium, siteDetailsSize, centerX, siteDetailsBaseline, middle, blue, 0)

	picture, err := encode(card)
	if err != nil {
		return nil, err
	}
	drawer.site, drawer.siteEntries = picture, thousands
	return picture, nil
}

// skyStop is a colour of the sky gradient and where it is, from the top (0) to the bottom (1).
type skyStop struct {
	at     float64
	colour [3]float64
}

var sky = []skyStop{
	{at: 0, colour: [3]float64{0xD9, 0xED, 0xFF}},
	{at: 0.45, colour: [3]float64{0xF7, 0xFA, 0xFF}},
	{at: 1, colour: [3]float64{0xAE, 0xCD, 0xF0}},
}

// wave is a soft hill behind the text: a line from the left edge to the right through two curves, filled below.
type wave struct {
	colour        color.NRGBA
	leftEdge      float32
	first, second [6]float32
}

var waves = []wave{
	{colour: color.NRGBA{R: 0x38, G: 0xA6, B: 0xE8, A: 0x29}, leftEdge: 470,
		first: [6]float32{240, 400, 420, 520, 640, 470}, second: [6]float32{860, 420, 1020, 360, 1200, 400}},
	{colour: color.NRGBA{R: blue.R, G: blue.G, B: blue.B, A: 0x38}, leftEdge: 540,
		first: [6]float32{260, 490, 460, 580, 700, 540}, second: [6]float32{900, 506, 1060, 470, 1200, 490}},
}

// frame is the look shared by every card: sky gradient, soft waves, the logo and the name.
func (drawer *Drawer) frame() *image.RGBA {
	card := image.NewRGBA(image.Rect(0, 0, Width, Height))

	for row := range Height {
		at := float64(row) / float64(Height-1)
		from, to := sky[0], sky[1]
		if at > to.at {
			from, to = sky[1], sky[2]
		}
		mix := (at - from.at) / (to.at - from.at)
		channel := func(index int) uint8 {
			return uint8(from.colour[index] + (to.colour[index]-from.colour[index])*mix)
		}
		fill(card, image.Rect(0, row, Width, row+1), color.NRGBA{R: channel(0), G: channel(1), B: channel(2), A: 0xFF})
	}

	for _, hill := range waves {
		path := vector.NewRasterizer(Width, Height)
		path.MoveTo(0, hill.leftEdge)
		path.CubeTo(hill.first[0], hill.first[1], hill.first[2], hill.first[3], hill.first[4], hill.first[5])
		path.CubeTo(hill.second[0], hill.second[1], hill.second[2], hill.second[3], hill.second[4], hill.second[5])
		path.LineTo(Width, Height)
		path.LineTo(0, Height)
		path.ClosePath()
		path.Draw(card, card.Bounds(), image.NewUniform(hill.colour), image.Point{})
	}

	logoBox := image.Rect(logoLeft, logoTop, logoLeft+logoSize, logoTop+logoSize)
	drawer.drawLogo(card, logoBox, logoCornerRadius)
	drawer.text(card, brandName, drawer.bold, brandSize, brandLeft, brandBaseline, start, navy, 0)
	drawer.text(card, languages, drawer.semibold, languagesSize, languagesRight, brandBaseline, end, blue, languagesSpacing)
	return card
}

// drawLogo draws the logo in a box with rounded corners.
func (drawer *Drawer) drawLogo(card *image.RGBA, box image.Rectangle, radius float32) {
	width, height := box.Dx(), box.Dy()
	scaled := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), drawer.logo, drawer.logo.Bounds(), draw.Src, nil)

	right, bottom := float32(width), float32(height)
	corners := vector.NewRasterizer(width, height)
	corners.MoveTo(radius, 0)
	corners.LineTo(right-radius, 0)
	corners.QuadTo(right, 0, right, radius)
	corners.LineTo(right, bottom-radius)
	corners.QuadTo(right, bottom, right-radius, bottom)
	corners.LineTo(radius, bottom)
	corners.QuadTo(0, bottom, 0, bottom-radius)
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
func (drawer *Drawer) text(card *image.RGBA, text string, face *font.Face, size, x, y float64, at anchor, colour color.NRGBA, spacing float64) {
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
		line := drawer.shaper.Shape(input)
		return line, float64(line.Advance)/64 + spacing*float64(len(line.Glyphs))
	}
	line, width := shape()
	if most := float64(Width - 2*textMargin); width > most {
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
			place := func(point opentype.SegmentPoint) (float32, float32) {
				return originX + point.X*scale, originY - point.Y*scale
			}
			for index, segment := range outline.Segments {
				switch segment.Op {
				case opentype.SegmentOpMoveTo:
					if index > 0 {
						path.ClosePath()
					}
					path.MoveTo(place(segment.Args[0]))
				case opentype.SegmentOpLineTo:
					path.LineTo(place(segment.Args[0]))
				case opentype.SegmentOpQuadTo:
					controlX, controlY := place(segment.Args[0])
					endX, endY := place(segment.Args[1])
					path.QuadTo(controlX, controlY, endX, endY)
				case opentype.SegmentOpCubeTo:
					firstX, firstY := place(segment.Args[0])
					secondX, secondY := place(segment.Args[1])
					endX, endY := place(segment.Args[2])
					path.CubeTo(firstX, firstY, secondX, secondY, endX, endY)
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
