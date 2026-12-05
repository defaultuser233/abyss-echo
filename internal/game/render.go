package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

var (
	colBg       = tcell.NewHexColor(0x04070b)
	colPanel    = tcell.NewHexColor(0x09131c)
	colPanelAlt = tcell.NewHexColor(0x0d1c26)
	colMapBg    = tcell.NewHexColor(0x03070a)
	colText     = tcell.NewHexColor(0xcbd6cf)
	colBone     = tcell.NewHexColor(0xf3ecd5)
	colDim      = tcell.NewHexColor(0x62777c)
	colFaint    = tcell.NewHexColor(0x25373e)
	colAmber    = tcell.NewHexColor(0xe0ad55)
	colGold     = tcell.NewHexColor(0xf7d27a)
	colRed      = tcell.NewHexColor(0xd25a6a)
	colBlood    = tcell.NewHexColor(0x8f2637)
	colBlue     = tcell.NewHexColor(0x78b6d6)
	colWater    = tcell.NewHexColor(0x54a7c7)
	colViolet   = tcell.NewHexColor(0xac8ade)
	colGreen    = tcell.NewHexColor(0x7fc79a)
	colWhisper  = tcell.NewHexColor(0xc77dbb)
	colCyan     = tcell.NewHexColor(0x63d3c4)

	styleBase         = tcell.StyleDefault.Background(colBg).Foreground(colText)
	styleDim          = styleBase.Foreground(colDim)
	styleFaint        = styleBase.Foreground(colFaint)
	styleBone         = styleBase.Foreground(colBone).Bold(true)
	styleAmber        = styleBase.Foreground(colAmber)
	styleGold         = styleBase.Foreground(colGold).Bold(true)
	styleRed          = styleBase.Foreground(colRed)
	styleBlood        = styleBase.Foreground(colBlood).Bold(true)
	styleBlue         = styleBase.Foreground(colBlue)
	styleViolet       = styleBase.Foreground(colViolet)
	styleGreen        = styleBase.Foreground(colGreen)
	styleWhisper      = styleBase.Foreground(colWhisper).Italic(true)
	styleCyan         = styleBase.Foreground(colCyan)
	stylePanel        = tcell.StyleDefault.Background(colPanel).Foreground(colText)
	stylePanelDim     = stylePanel.Foreground(colDim)
	stylePanelFaint   = stylePanel.Foreground(colFaint)
	stylePanelGold    = stylePanel.Foreground(colGold).Bold(true)
	stylePanelCyan    = stylePanel.Foreground(colCyan)
	stylePanelRed     = stylePanel.Foreground(colRed)
	styleModalBg      = tcell.StyleDefault.Background(colPanelAlt).Foreground(colText)
	styleModalDim     = styleModalBg.Foreground(colDim)
	styleModalGold    = styleModalBg.Foreground(colGold).Bold(true)
	styleModalCyan    = styleModalBg.Foreground(colCyan)
	styleModalRed     = styleModalBg.Foreground(colRed)
	styleModalWhisper = styleModalBg.Foreground(colWhisper).Italic(true)
	styleBorder       = styleBase.Foreground(colDim)
	styleBorderWarm   = styleBase.Foreground(colAmber).Dim(true)
)

type brush struct {
	screen tcell.Screen
	w, h   int
}

func newBrush(screen tcell.Screen) *brush {
	w, h := screen.Size()
	return &brush{screen: screen, w: w, h: h}
}

func (a *App) draw() {
	if a.screen == nil {
		return
	}
	b := newBrush(a.screen)
	if b.w < 46 || b.h < 16 {
		a.drawTooSmall(b)
		b.screen.Show()
		return
	}
	b.fill(styleBase)

	m := a.model
	if m.modal != nil && m.modal.Kind == ModalHelp {
		a.drawHelp(b)
		b.screen.Show()
		return
	}

	switch m.phase {
	case PhaseTitle:
		a.drawTitle(b)
	case PhaseIntro:
		a.drawIntro(b)
	case PhasePlaying:
		a.drawGame(b)
	case PhaseEnding:
		a.drawEnding(b)
	}
	if m.modal != nil && m.modal.Kind != ModalHelp {
		a.drawModal(b)
	}
	b.screen.Show()
}

func (b *brush) fill(style tcell.Style) {
	b.screen.Fill(' ', style)
}

func (b *brush) put(x, y int, style tcell.Style, text string) int {
	if y < 0 || y >= b.h || text == "" {
		return x
	}
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		width := g.Width()
		if width < 0 {
			width = 0
		}
		if x >= b.w {
			return x
		}
		if x >= 0 && x+width <= b.w {
			b.screen.Put(x, y, g.Str(), style)
		}
		x += width
	}
	return x
}

func (b *brush) putClipped(x, y, maxWidth int, style tcell.Style, text string) int {
	if maxWidth <= 0 {
		return x
	}
	end := x + maxWidth
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		width := g.Width()
		if width < 0 {
			width = 0
		}
		if x+width > end {
			break
		}
		if x >= 0 && x+width <= b.w {
			b.screen.Put(x, y, g.Str(), style)
		}
		x += width
	}
	return x
}

func (b *brush) center(y int, style tcell.Style, text string) {
	width := uniseg.StringWidth(text)
	x := (b.w - width) / 2
	if x < 0 {
		x = 0
	}
	b.putClipped(x, y, b.w, style, text)
}

func (b *brush) centerIn(x, width, y int, style tcell.Style, text string) {
	textWidth := uniseg.StringWidth(text)
	px := x + (width-textWidth)/2
	if px < x {
		px = x
	}
	b.putClipped(px, y, width, style, text)
}

func (b *brush) right(y int, style tcell.Style, text string) {
	width := uniseg.StringWidth(text)
	x := b.w - 1 - width
	if x < 0 {
		x = 0
	}
	b.putClipped(x, y, b.w, style, text)
}

func (b *brush) panel(x, y, w, h int, border, fill tcell.Style, title string) {
	if w < 2 || h < 2 || x >= b.w || y >= b.h {
		return
	}
	for yy := y; yy < y+h && yy < b.h; yy++ {
		for xx := x; xx < x+w && xx < b.w; xx++ {
			if xx >= 0 && yy >= 0 {
				b.screen.Put(xx, yy, " ", fill)
			}
		}
	}
	right := x + w - 1
	bottom := y + h - 1
	b.put(x, y, border, "╭")
	b.put(right, y, border, "╮")
	b.put(x, bottom, border, "╰")
	b.put(right, bottom, border, "╯")
	for xx := x + 1; xx < right; xx++ {
		b.put(xx, y, border, "─")
		b.put(xx, bottom, border, "─")
	}
	for yy := y + 1; yy < bottom; yy++ {
		b.put(x, yy, border, "│")
		b.put(right, yy, border, "│")
	}
	if title != "" {
		label := truncateText(" "+title+" ", maxInt(0, w-4))
		if label != "" {
			b.put(x+2, y, border, label)
		}
	}
}

func (b *brush) panelDouble(x, y, w, h int, border, fill tcell.Style, title string) {
	if w < 2 || h < 2 || x >= b.w || y >= b.h {
		return
	}
	for yy := y; yy < y+h && yy < b.h; yy++ {
		for xx := x; xx < x+w && xx < b.w; xx++ {
			if xx >= 0 && yy >= 0 {
				b.screen.Put(xx, yy, " ", fill)
			}
		}
	}
	right := x + w - 1
	bottom := y + h - 1
	b.put(x, y, border, "╔")
	b.put(right, y, border, "╗")
	b.put(x, bottom, border, "╚")
	b.put(right, bottom, border, "╝")
	for xx := x + 1; xx < right; xx++ {
		b.put(xx, y, border, "═")
		b.put(xx, bottom, border, "═")
	}
	for yy := y + 1; yy < bottom; yy++ {
		b.put(x, yy, border, "║")
		b.put(right, yy, border, "║")
	}
	if title != "" {
		label := truncateText("  "+title+"  ", maxInt(0, w-4))
		if label != "" {
			b.put(x+2, y, border, label)
		}
	}
}

func (a *App) drawTooSmall(b *brush) {
	b.fill(styleBase)
	if b.w < 20 || b.h < 5 {
		return
	}
	boxW := minInt(46, b.w-2)
	boxH := minInt(7, b.h-2)
	x := (b.w - boxW) / 2
	y := (b.h - boxH) / 2
	b.panelDouble(x, y, boxW, boxH, styleBorderWarm, stylePanel, "窗口过小")
	b.centerIn(x, boxW, y+2, styleBone, "终端太小")
	b.centerIn(x, boxW, y+3, styleDim, "请调整到至少 46 × 16")
	b.centerIn(x, boxW, y+4, styleCyan, fmt.Sprintf("当前 %d × %d", b.w, b.h))
}

func drawStars(b *brush, seed int64, maxY int) {
	if maxY > b.h {
		maxY = b.h
	}
	seedBits := uint64(seed)
	for y := 0; y < maxY; y++ {
		for x := 0; x < b.w; x++ {
			h := uint64(x)*0x9e3779b1 ^ uint64(y)*0x85ebca6b ^ seedBits
			if h%811 >= 2 {
				continue
			}
			style := styleFaint
			glyph := "·"
			switch {
			case h%13 == 0:
				style = styleCyan.Dim(true)
				glyph = "✦"
			case h%7 == 0:
				style = styleDim
			}
			b.put(x, y, style, glyph)
		}
	}
}

func drawOcean(b *brush, y int, seed int64) {
	if y < 0 {
		return
	}
	for row := 0; row < 2 && y+row < b.h; row++ {
		for x := 0; x < b.w; x++ {
			v := (x*7 + row*19 + positiveMod(seed, 23)) % 29
			if v < 5 {
				style := styleBase.Foreground(colFaint)
				if row == 0 {
					style = styleBase.Foreground(colDim)
				}
				b.put(x, y+row, style, "~")
			}
		}
	}
}

func truncateText(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if uniseg.StringWidth(text) <= width {
		return text
	}
	var builder strings.Builder
	used := 0
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		w := g.Width()
		if used+w > width {
			break
		}
		builder.WriteString(g.Str())
		used += w
	}
	return builder.String()
}

func wrapText(text string, width int) []string {
	if width < 1 {
		return []string{""}
	}
	paragraphs := strings.Split(text, "\n")
	lines := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		if paragraph == "" {
			lines = append(lines, "")
			continue
		}
		var builder strings.Builder
		lineWidth := 0
		g := uniseg.NewGraphemes(paragraph)
		hasContent := false
		for g.Next() {
			cluster := g.Str()
			w := g.Width()
			if w < 0 {
				w = 0
			}
			if lineWidth+w > width && hasContent {
				lines = append(lines, builder.String())
				builder.Reset()
				lineWidth = 0
				hasContent = false
				if cluster == " " || cluster == "\t" {
					continue
				}
			}
			builder.WriteString(cluster)
			lineWidth += w
			hasContent = true
		}
		if hasContent || builder.Len() > 0 {
			lines = append(lines, builder.String())
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

func positiveMod(v, n int64) int {
	if n <= 0 {
		return 0
	}
	r := v % n
	if r < 0 {
		r += n
	}
	return int(r)
}
