package game

import (
	"fmt"
	"strings"

	"github.com/rivo/uniseg"
)

func (a *App) drawTitle(b *brush) {
	m := a.model
	b.fill(styleBase)
	drawStars(b, m.seed, b.h-5)

	art := []string{
		"              ╭───────────╮",
		"           ╭──╯           ╰──╮",
		"          ╱       ◉         ╲",
		"         │        ╱ ╲         │",
		"          ╲      ╱   ╲       ╱",
		"           ╰──╮ ╱     ╲ ╭──╯",
		"              ╰╯       ╰╯",
	}
	showArt := b.w >= 52 && b.h >= 23
	contentHeight := 9
	if showArt {
		contentHeight += len(art) + 1
	}
	start := (b.h - contentHeight) / 2
	if start < 1 {
		start = 1
	}

	if showArt {
		for i, line := range art {
			b.center(start+i, styleDim, line)
		}
		start += len(art) + 1
	}

	b.center(start, styleBone, "深 渊 回 响")
	b.center(start+1, styleAmber, "E C H O E S   O F   T H E   A B Y S S")

	quote := titleQuotes[positiveMod(m.seed^0x5eed, int64(len(titleQuotes)))]
	for i, line := range wrapText(quote, minInt(58, b.w-8)) {
		b.center(start+3+i, styleWhisper, line)
	}

	menuY := start + 6
	if menuY < b.h-5 {
		if b.w >= 78 {
			b.center(menuY, styleBase, "[ Enter ] 踏入雾港      [ ? ] 调查手册      [ Esc / Q ] 离开")
		} else {
			b.center(menuY, styleBase, "[ Enter ] 踏入雾港")
			b.center(menuY+1, styleDim, "[ ? ] 调查手册    [ Esc ] 退出")
		}
	}

	if b.h >= 22 {
		drawOcean(b, b.h-4, m.seed)
	}
	b.center(b.h-2, styleFaint, "1927 · 雾港 · 一处不该存在的海岸")
	if b.w > 72 {
		b.put(2, b.h-1, styleFaint, fmt.Sprintf("seed %d", m.seed))
	}
}

func (a *App) drawIntro(b *brush) {
	b.fill(styleBase)
	drawStars(b, a.model.seed+17, b.h/2)

	boxW := minInt(76, b.w-6)
	bodyW := boxW - 6
	type introLine struct {
		text  string
		amber bool
	}
	var content []introLine
	for _, paragraph := range introParagraphs {
		for _, line := range wrapText(paragraph, bodyW) {
			content = append(content, introLine{text: line, amber: strings.HasPrefix(paragraph, "不要让灯")})
		}
		content = append(content, introLine{})
	}
	maxH := b.h - 4
	if len(content)+5 > maxH {
		content = content[:0]
		for _, line := range introCompact {
			for _, wrapped := range wrapText(line, bodyW) {
				content = append(content, introLine{
					text:  wrapped,
					amber: strings.HasPrefix(line, "不要让灯") || strings.HasPrefix(line, "不要回应"),
				})
			}
		}
	}
	boxH := minInt(maxH, len(content)+5)
	x := (b.w - boxW) / 2
	y := (b.h - boxH) / 2
	b.panel(x, y, boxW, boxH, styleBorder, stylePanel, "调查简报 // 雾港，1927")

	bodyX := x + 3
	lineY := y + 2
	for _, line := range content {
		if lineY >= y+boxH-3 {
			break
		}
		style := stylePanel
		if line.amber {
			style = stylePanel.Foreground(colAmber)
		}
		b.putClipped(bodyX, lineY, bodyW, style, line.text)
		lineY++
	}

	footer := "Enter 踏入教堂      Esc 返回标题      ? 调查手册"
	if uniseg.StringWidth(footer) > bodyW {
		footer = "Enter 继续   Esc 返回   ? 手册"
	}
	b.center(y+boxH-2, stylePanelDim, footer)
}

