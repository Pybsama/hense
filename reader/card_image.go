package reader

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Static DM Sans instances and rasterized Hense/provider marks from public/.
// The renderer needs no browser, remote fonts, uploads or AI calls.
//
//go:embed cards/*
var assets embed.FS

func cardFont(file string) *opentype.Font {
	raw, err := assets.ReadFile("cards/" + file + ".ttf")
	if err != nil {
		panic(err)
	}
	f, err := opentype.Parse(raw)
	if err != nil {
		panic(err)
	}
	return f
}

var regular, bold = cardFont("dm500"), cardFont("dm680")
var mint = color.RGBA{158, 245, 205, 255}
var white = color.RGBA{247, 248, 250, 255}
var muted = color.RGBA{173, 179, 190, 255}
var ink = color.RGBA{16, 18, 21, 255}

// Serialize cold renders to cap peak memory on the small VPS. The cache holds
// only encoded results, keyed by the actual public fields, never request URLs.
var cards = struct {
	sync.Mutex
	data  map[shareCard][]byte
	order []shareCard
}{data: make(map[shareCard][]byte)}

func (c shareCard) png() ([]byte, error) {
	cards.Lock()
	defer cards.Unlock()
	if data, ok := cards.data[c]; ok {
		return data, nil
	}
	data, err := c.render()
	if err != nil {
		return nil, err
	}
	if len(cards.order) >= 128 {
		delete(cards.data, cards.order[0])
		cards.order = cards.order[1:]
	}
	cards.order = append(cards.order, c)
	cards.data[c] = data
	return data, nil
}

type canvas struct{ *image.RGBA }

func (g canvas) mark(name string, x, y, width, opacity int) {
	raw, err := assets.ReadFile("cards/" + name + ".png")
	if err != nil {
		return
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return
	}
	h := width * src.Bounds().Dy() / src.Bounds().Dx()
	dst := image.Rect(x, y, x+width, y+h)
	if width != src.Bounds().Dx() {
		scaled := image.NewRGBA(image.Rect(0, 0, width, h))
		xdraw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), src, src.Bounds(), draw.Src, nil)
		src = scaled
	}
	draw.DrawMask(g, dst, src, image.Point{}, image.NewUniform(color.Alpha{uint8(opacity)}), image.Point{}, draw.Over)
}

func face(f *opentype.Font, size int) font.Face {
	result, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72})
	if err != nil {
		panic(err)
	}
	return result
}
func (g canvas) text(f font.Face, s string, x, y int, col color.Color) int {
	d := font.Drawer{Dst: g, Src: image.NewUniform(col), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
	return d.Dot.X.Round()
}
func width(f font.Face, s string) int { return font.MeasureString(f, s).Ceil() }
func fit(f font.Face, s string, max int) string {
	if width(f, s) <= max {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && width(f, string(runes)+"…") > max {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimSpace(string(runes)) + "…"
}
func (g canvas) lines(s string, size, y, max, count int, col color.Color) {
	f := face(bold, size)
	for i := 0; i < count && s != ""; i++ {
		line := fit(f, s, max)
		if line != s && i < count-1 {
			cut := strings.TrimSuffix(line, "…")
			if space := strings.LastIndexByte(cut, ' '); space > len(cut)/2 {
				cut = cut[:space]
			}
			line = cut
			s = strings.TrimSpace(strings.TrimPrefix(s, cut))
		} else {
			s = ""
		}
		if i > 0 && size > 60 {
			col = mint
		}
		g.text(f, line, 76, y, col)
		y += size + 9
	}
}
func (g canvas) author(c shareCard, large bool) {
	name := c.Name
	if name == "" {
		name = c.Handle
	}
	if name == "" {
		name = "Hense"
	}
	radius, cy, size := 32, 535, 36
	if large {
		radius, cy, size = 72, 276, 72
	}
	cx := 76 + radius
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				g.SetRGBA(cx+x, cy+y, mint)
			}
		}
	}
	f := face(bold, size)
	initial := strings.ToUpper(string([]rune(name)[0]))
	g.text(f, initial, cx-width(f, initial)/2, cy+size/3, ink)
	x := cx + radius + 22
	if large {
		g.text(f, fit(f, name, 750), x, cy, white)
		g.text(face(regular, 40), "@"+c.Handle, x, cy+57, muted)
	} else {
		handle := face(regular, 34)
		end := g.text(f, fit(f, name, 1060-x-width(handle, "@"+c.Handle)), x, cy+12, white)
		g.text(handle, "@"+c.Handle, end+17, cy+12, muted)
	}
}
func (c shareCard) render() ([]byte, error) {
	g := canvas{image.NewRGBA(image.Rect(0, 0, 1200, 630))}
	draw.Draw(g, g.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
	for x := 588; x < 1200; x += 24 {
		for y := 6; y < 630; y += 24 {
			a := (x - 588 + y/3) / 25
			draw.Draw(g, image.Rect(x, y, x+3, y+3), image.NewUniform(color.RGBA{16 + uint8(a), 18 + uint8(a), 21 + uint8(a), 255}), image.Point{}, draw.Src)
		}
	}
	g.mark("logo", 76, 66, 187, 255)
	switch c.Kind {
	case "post":
		g.mark("mark", 835, 315, 440, 23)
		if c.Tool != "" {
			f := face(bold, 36)
			x := 1124 - width(f, c.Tool)
			g.mark(c.Tool, x-60, 67, 44, 255)
			g.text(f, c.Tool, x, 102, white)
		}
		g.lines(c.Text, 76, 254, 1030, 3, white)
		g.author(c, false)
	case "profile":
		g.mark("mark", 786, 106, 590, 32)
		g.author(c, true)
		g.lines(c.Text, 40, 435, 880, 3, muted)
	case "explore":
		tool := c.Tool
		if tool == "" || tool == "Bolt" {
			g.mark("mark", 824, 138, 480, 100)
		} else {
			g.mark(tool, 806, 147, 330, 255)
		}
		if tool == "" {
			tool = "AI"
		}
		f := face(bold, 72)
		g.text(f, "What people build", 76, 305, white)
		g.text(f, "with "+tool, 76, 395, mint)
	default:
		g.mark("mark", 835, 106, 590, 255)
		f := face(bold, 80)
		g.text(f, "See what people", 76, 300, white)
		x := g.text(f, "are doing ", 76, 392, white)
		g.text(f, "with AI.", x, 392, mint)
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	err := enc.Encode(&buf, g)
	return buf.Bytes(), err
}
