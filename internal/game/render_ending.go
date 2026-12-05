package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type endingRow struct {
	text   string
	style  tcell.Style
	center bool
}

func endingBox(w, h int) (x, y, boxW, boxH int) {
	boxW = minInt(84, w-4)
	boxH = minInt(26, h-2)
	x = (w - boxW) / 2
	y = (h - boxH) / 2
	return
}

func endingStyles(kind EndingKind) (titleStyle, border tcell.Style) {
	titleStyle = styleGold
	border = styleBorderWarm
	switch kind {
	case EndingSeal:
		titleStyle = styleGold
		border = styleGold.Dim(true)
	case EndingEmbrace:
		titleStyle = styleBase.Foreground(colViolet).Bold(true)
		border = styleViolet.Dim(true)
	case EndingDeath:
		titleStyle = styleRed.Bold(true)
		border = styleRed.Dim(true)
	case EndingMadness:
		titleStyle = styleWhisper.Bold(true)
		border = styleWhisper.Dim(true)
	case EndingCrackedDawn:
		titleStyle = styleAmber.Bold(true)
		border = styleAmber.Dim(true)
	case EndingHollow:
		titleStyle = styleBase.Foreground(colDim).Bold(true)
		border = styleBase.Foreground(colDim).Dim(true)
	case EndingEcho:
		titleStyle = styleCyan.Bold(true)
		border = styleCyan.Dim(true)
	case EndingThreshold:
		titleStyle = styleWhisper.Bold(true)
		border = styleRed.Dim(true)
	}
	return
}

func endingRows(m *Model, boxW int, titleStyle tcell.Style) []endingRow {
	if m.ending == nil {
		return nil
	}
	var rows []endingRow
	add := func(text string, style tcell.Style, center bool) {
		rows = append(rows, endingRow{text: text, style: style, center: center})
	}
	add("◇  终 局  ◇", styleDim, true)
	add("", stylePanel, false)
	add(m.ending.Title, titleStyle, true)
	add(m.ending.English, styleDim, true)
	ruleW := minInt(38, boxW-12)
	add(strings.Repeat("─", ruleW/2)+" ◈ "+strings.Repeat("─", ruleW-ruleW/2-3), styleFaint, true)
	add("", stylePanel, false)
	for _, paragraph := range m.ending.Body {
		for _, line := range wrapText(paragraph, boxW-8) {
			add(line, stylePanel, false)
		}
		add("", stylePanel, false)
	}
	stats := fmt.Sprintf("抵达 第%s层   ·   刻印 %d/%d   ·   理智 %d   ·   回合 %d",
		chineseNumber(m.depth), m.seals, TotalSeals, maxInt(0, m.san), m.turn)
	if boxW < 56 {
		stats = fmt.Sprintf("第%s层 · 刻印 %d/%d · 理智 %d · 回合 %d",
			chineseNumber(m.depth), m.seals, TotalSeals, maxInt(0, m.san), m.turn)
	}
	add(stats, stylePanelCyan, true)
	add(fmt.Sprintf("本局种子 %d", m.seed), styleDim, true)
	add("", stylePanel, false)
	add("R 重新调查      Esc 返回标题      Q 离开", stylePanelGold, true)
	return rows
}

func (a *App) drawEnding(b *brush) {
	b.fill(styleBase)
	m := a.model
	if m.ending == nil {
		return
	}
	drawStars(b, m.seed+71, b.h)

	titleStyle, border := endingStyles(m.ending.Kind)
	x, y, boxW, boxH := endingBox(b.w, b.h)
	b.panelDouble(x, y, boxW, boxH, border, stylePanel, "终局卷宗 // FINAL DOSSIER")

	rows := endingRows(m, boxW, titleStyle)
	contentTop := y + 1
	contentRows := maxInt(1, boxH-4)
	maxScroll := maxInt(0, len(rows)-contentRows)
	scroll := m.endScroll
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}
	for i := 0; i < contentRows && scroll+i < len(rows); i++ {
		r := rows[scroll+i]
		if r.center {
			b.centerIn(x, boxW, contentTop+i, r.style, r.text)
		} else {
			b.putClipped(x+4, contentTop+i, boxW-8, r.style, r.text)
		}
	}

	footer := "R 重新调查   Esc 返回标题   Q 离开"
	if boxW < 56 {
		footer = "R 重开   Esc 标题   Q 退出"
	}
	if maxScroll > 0 {
		if boxW < 56 {
			footer = fmt.Sprintf("↑↓ %d/%d   R 重开   Esc 标题   Q 退出", scroll+1, maxScroll+1)
		} else {
			footer = fmt.Sprintf("↑↓ 滚动 %d/%d   R 重新调查   Esc 标题   Q 离开", scroll+1, maxScroll+1)
		}
	}
	b.centerIn(x, boxW, y+boxH-2, styleDim, footer)
}
