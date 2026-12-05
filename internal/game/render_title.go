package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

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
		b.centerIn(x, boxW, cy, styleFaint, "M I S K A T O N I C   A R C H I V E S   ·   1 9 2 7")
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

	b.centerIn(x, boxW, cy, styleGold, "深 渊 回 响")
	cy++
	b.centerIn(x, boxW, cy, stylePanelCyan, "E C H O E S   O F   T H E   A B Y S S")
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

	items := []string{"踏入雾港", "调查手册", "离开"}
	if m.SaveAvailable {
		items = append([]string{"继续上次调查"}, items...)
	}
	if m.menuIndex >= len(items) {
		m.menuIndex = len(items) - 1
	}
	if cy+len(items) > y+boxH-2 {
		cy = y + boxH - 2 - len(items)
	}
	selected := tcell.StyleDefault.Background(colGold).Foreground(colBg).Bold(true)
	for i, label := range items {
		if i == m.menuIndex {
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

	boxW := minInt(84, b.w-6)
	boxH := minInt(28, b.h-4)
	if boxH < 12 {
		boxW = b.w - 2
		boxH = b.h - 2
	}
	x := (b.w - boxW) / 2
	y := (b.h - boxH) / 2
	b.panelDouble(x, y, boxW, boxH, styleBorderWarm, stylePanel, "调查简报 // CASE FILE")

	bodyX := x + 3
	bodyW := boxW - 6
	type introLine struct {
		text  string
		style tcell.Style
	}
	var lines []introLine
	useCompact := b.h < 22
	if useCompact {
		for _, paragraph := range introCompact {
			style := stylePanel
			if strings.HasPrefix(paragraph, "不要让灯") || strings.HasPrefix(paragraph, "不要回应") {
				style = stylePanelGold
			}
			for _, wrapped := range wrapText(paragraph, bodyW) {
				lines = append(lines, introLine{text: wrapped, style: style})
			}
		}
	} else {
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
	}

	viewTop := y + 2
	viewH := maxInt(1, boxH-4)
	maxScroll := maxInt(0, len(lines)-viewH)
	if m.introScroll > maxScroll {
		m.introScroll = maxScroll
	}
	if m.introScroll < 0 {
		m.introScroll = 0
	}
	offset := 0
	if maxScroll == 0 && len(lines) < viewH {
		offset = (viewH - len(lines)) / 2
	}
	for i := 0; i < viewH && m.introScroll+i < len(lines); i++ {
		line := lines[m.introScroll+i]
		b.putClipped(bodyX, viewTop+offset+i, bodyW, line.style, line.text)
	}

	footer := "Enter 踏入教堂      Esc 返回标题      ? 调查手册"
	if boxW < 54 {
		footer = "Enter 开始   Esc 返回   ? 手册"
	}
	if maxScroll > 0 {
		if boxW < 54 {
			footer = fmt.Sprintf("↑↓ %d/%d   Enter 开始   Esc 返回", m.introScroll+1, maxScroll+1)
		} else {
			footer = fmt.Sprintf("↑↓ 滚动 %d/%d      Enter 开始调查      Esc 返回", m.introScroll+1, maxScroll+1)
		}
	}
	b.centerIn(x, boxW, y+boxH-2, stylePanelGold, footer)
}
