package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type introLine struct {
	text  string
	style tcell.Style
}

func titleMenuItems(m *Model) []string {
	items := []string{"踏入雾港", "调查手册", "离开"}
	if m.SaveAvailable {
		items = append([]string{"继续上次调查"}, items...)
	}
	return items
}

func introBox(w, h int) (x, y, boxW, boxH int) {
	boxW = minInt(84, w-6)
	boxH = minInt(28, h-4)
	if boxH < 12 {
		boxW = w - 2
		boxH = h - 2
	}
	x = (w - boxW) / 2
	y = (h - boxH) / 2
	return
}

func introLines(bodyW int, compact bool) []introLine {
	var lines []introLine
	if compact {
		for _, paragraph := range introCompact {
			style := stylePanel
			if strings.HasPrefix(paragraph, "不要让灯") || strings.HasPrefix(paragraph, "不要回应") {
				style = stylePanelGold
			}
			for _, wrapped := range wrapText(paragraph, bodyW) {
				lines = append(lines, introLine{text: wrapped, style: style})
			}
		}
		return lines
	}
	for _, paragraph := range introParagraphs {
		style := stylePanel
		if strings.HasPrefix(paragraph, "不要让灯") {
			style = stylePanelGold
		}
		for _, wrapped := range wrapText(paragraph, bodyW) {
			lines = append(lines, introLine{text: wrapped, style: style})
		}
		lines = append(lines, introLine{})
	}
	return lines
}

func (a *App) drawTitle(b *brush) {
	m := a.model
	b.fill(styleBase)
	drawStars(b, m.seed, b.h)
	if b.h >= 22 {
		drawOcean(b, b.h-5, m.seed)
	}

	boxW := minInt(80, b.w-6)
	boxH := minInt(25, b.h-4)
	if boxH < 14 {
		boxW = b.w - 2
		boxH = b.h - 2
	}
	x := (b.w - boxW) / 2
	y := (b.h - boxH) / 2
	b.panelDouble(x, y, boxW, boxH, styleBorderWarm, stylePanel, "")

	cy := y + 1
	if boxH >= 22 && boxW >= 60 {
		b.centerIn(x, boxW, cy, styleFaint, "F O G   H A R B O R   A R C H I V E S   ·   1 9 2 7")
		cy += 2
		art := []string{
			"              ╭───────────╮",
			"           ╭──╯           ╰──╮",
			"         ╭─╯      ◉ ◉       ╰─╮",
			"        ╱      ╱   ◉   ╲      ╲",
			"       │      ╱    ╱ ╲    ╲      │",
			"        ╲      ╲   ╲ ╱   ╱      ╱",
			"         ╰─╮     ╲   ╱     ╭─╯",
			"           ╰──╮   ╲ ╱   ╭──╯",
			"              ╰───────────╯",
		}
		for _, line := range art {
			b.centerIn(x, boxW, cy, styleCyan.Dim(true), line)
			cy++
		}
		cy++
	} else {
		cy++
	}

	b.centerIn(x, boxW, cy, styleGold, "F H T A G N")
	cy++
	b.centerIn(x, boxW, cy, stylePanelCyan, "B E N E A T H   T H E   T I D E")
	cy++

	ruleW := minInt(50, boxW-10)
	if ruleW >= 10 {
		left := (ruleW - 3) / 2
		rule := strings.Repeat("─", left) + " ◈ " + strings.Repeat("─", ruleW-3-left)
		b.centerIn(x, boxW, cy, styleFaint, rule)
	}
	cy++

	quote := titleQuotes[positiveMod(m.seed^0x5eed, int64(len(titleQuotes)))]
	if boxH >= 16 {
		cy++
		for _, line := range wrapText(quote, minInt(60, boxW-8)) {
			b.centerIn(x, boxW, cy, styleWhisper, line)
			cy++
		}
		cy++
	}

	items := titleMenuItems(m)
	if cy+len(items) > y+boxH-2 {
		cy = y + boxH - 2 - len(items)
	}
	selectedIndex := m.menuIndex
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(items) {
		selectedIndex = len(items) - 1
	}
	selected := tcell.StyleDefault.Background(colGold).Foreground(colBg).Bold(true)
	for i, label := range items {
		if i == selectedIndex {
			b.centerIn(x, boxW, cy+i, selected, "  ▸  "+label+"  ")
		} else {
			b.centerIn(x, boxW, cy+i, stylePanelDim, "     "+label+"  ")
		}
	}

	footer := "↑↓ 选择   Enter 确认   Esc 离开"
	if boxW < 54 {
		footer = "↑↓ 选择   Enter 确认"
	}
	b.centerIn(x, boxW, y+boxH-2, styleFaint, footer)
}

func (a *App) drawIntro(b *brush) {
	m := a.model
	b.fill(styleBase)
	drawStars(b, m.seed+17, b.h/2)

	x, y, boxW, boxH := introBox(b.w, b.h)
	b.panelDouble(x, y, boxW, boxH, styleBorderWarm, stylePanel, "调查简报 // CASE FILE")

	bodyX := x + 3
	bodyW := boxW - 6
	lines := introLines(bodyW, b.h < 22)

	viewTop := y + 2
	viewH := maxInt(1, boxH-4)
	maxScroll := maxInt(0, len(lines)-viewH)
	scroll := m.introScroll
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}
	offset := 0
	if maxScroll == 0 && len(lines) < viewH {
		offset = (viewH - len(lines)) / 2
	}
	for i := 0; i < viewH && scroll+i < len(lines); i++ {
		line := lines[scroll+i]
		b.putClipped(bodyX, viewTop+offset+i, bodyW, line.style, line.text)
	}

	footer := "Enter 踏入教堂      Esc 返回标题      ? 调查手册"
	if boxW < 54 {
		footer = "Enter 开始   Esc 返回   ? 手册"
	}
	if maxScroll > 0 {
		if boxW < 54 {
			footer = fmt.Sprintf("↑↓ %d/%d   Enter 开始   Esc 返回", scroll+1, maxScroll+1)
		} else {
			footer = fmt.Sprintf("↑↓ 滚动 %d/%d      Enter 开始调查      Esc 返回", scroll+1, maxScroll+1)
		}
	}
	b.centerIn(x, boxW, y+boxH-2, stylePanelGold, footer)
}
