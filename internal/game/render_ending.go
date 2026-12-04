package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

func (a *App) drawEnding(b *brush) {
	b.fill(styleBase)
	m := a.model
	if m.ending == nil {
		return
	}
	drawStars(b, m.seed+71, b.h/2)
	compact := b.h < 24
	endingY, titleY, englishY, ruleY, bodyY := 1, 4, 5, 7, 9
	if compact {
		endingY, titleY, englishY, ruleY, bodyY = 0, 2, 3, 5, 7
	}
	b.center(endingY, styleDim, "终 局  //  E N D I N G")

	titleStyle := styleBone
	switch m.ending.Kind {
	case EndingSeal:
		titleStyle = styleAmber.Bold(true)
	case EndingEmbrace:
		titleStyle = styleViolet.Bold(true)
	case EndingDeath:
		titleStyle = styleRed.Bold(true)
	case EndingMadness:
		titleStyle = styleWhisper.Bold(true)
	}
	b.center(titleY, titleStyle, m.ending.Title)
	b.center(englishY, styleDim, m.ending.English)

	ruleW := minInt(34, b.w-10)
	b.put((b.w-ruleW)/2, ruleY, styleFaint, strings.Repeat("─", ruleW))

	bodyW := minInt(62, b.w-8)
	bodyX := (b.w - bodyW) / 2
	statsY := b.h - 4
	lineY := bodyY
	for _, paragraph := range m.ending.Body {
		for _, line := range wrapText(paragraph, bodyW) {
			if lineY >= statsY-1 {
				break
			}
			b.putClipped(bodyX, lineY, bodyW, tcell.StyleDefault.Background(colBg).Foreground(colText), line)
			lineY++
		}
		lineY++
	}

	stats := fmt.Sprintf("抵达 第%s层  ·  刻印 %d/%d  ·  回合 %d",
		chineseNumber(m.depth), m.seals, TotalSeals, m.turn)
	b.center(statsY, styleDim, stats)
	prompt := "R 重新调查    Esc 返回标题    Q 离开"
	if b.w < 58 {
		prompt = "R 重启   Esc 标题   Q 退出"
	}
	b.center(statsY+2, styleBone, prompt)
}

