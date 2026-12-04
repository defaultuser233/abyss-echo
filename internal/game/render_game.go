package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

func (a *App) drawGame(b *brush) {
	m := a.model
	if m.level == nil {
		return
	}
	b.fill(styleBase)
	const (
		logRows        = 8
		sidebarMinRows = 19
	)
	rows := logRows
	if b.h-3-rows < 6 {
		rows = b.h - 3 - 6
	}
	if rows < 3 {
		rows = 3
	}
	footerY := b.h - 1 - rows
	mapY := 2
	mapH := footerY - mapY
	sidebar := b.w >= 88 && mapH >= sidebarMinRows
	mapX := 1
	mapW := b.w - 2
	sideX, sideW := 0, 0
	if sidebar {
		sideW = 25
		sideX = b.w - sideW - 1
		mapW = sideX - mapX - 3
		if mapW < 44 {
			sidebar = false
			mapW = b.w - 2
		}
	}

	a.drawHeader(b)
	floor := floorInfoFor(m.depth)
	title := fmt.Sprintf("%s层 · %s", chineseNumber(m.depth), floor.Name)
	a.drawMap(b, mapX, mapY, mapW, mapH, title)
	if sidebar {
		a.drawSidebar(b, sideX, mapY, sideW, mapH)
	}
	a.drawFooter(b, footerY, sidebar, rows)
}

func (a *App) drawHeader(b *brush) {
	m := a.model
	left := "◈ 深渊回响"
	b.put(1, 0, styleBone, left)
	x := 1 + uniseg.StringWidth(left)
	if b.w > 96 {
		b.put(x, 0, styleFaint, "  /  雾港调查记录")
	}

	floor := floorInfoFor(m.depth)
	right := fmt.Sprintf("第%s层 · %s", chineseNumber(m.depth), floor.Name)
	b.right(0, styleDim, right)

	dir := ""
	if m.level.StairsKnown {
		dir = directionName(m.player, m.level.Stairs)
	}
	stairsHint := "阶梯的位置还不清楚。"
	if dir != "" {
		stairsHint = fmt.Sprintf("阶梯在%s。", dir)
	}
	gateHint := "潮汐之门的位置还不清楚。"
	if dir != "" {
		gateHint = fmt.Sprintf("潮汐之门在%s。", dir)
	}
	gate := m.depth == TotalSeals
	status := ""
	switch {
	case m.player == m.level.Stairs && gate && m.seals == TotalSeals:
		status = "你站在潮汐之门前。按 Enter 做出选择。"
	case m.player == m.level.Stairs && gate:
		status = fmt.Sprintf("潮汐之门还缺%s。", sealName(m.depth))
	case m.player == m.level.Stairs && m.level.SealTaken:
		status = "你站在阶梯上。按 Enter 下潜。"
	case m.player == m.level.Stairs:
		status = fmt.Sprintf("盐晶封住了阶梯。还需要%s。", sealName(m.depth))
	case gate && m.seals == TotalSeals:
		status = "三枚刻印归位。" + gateHint
	case gate:
		status = gateHint
	case m.level.SealTaken:
		status = "封印已松动。" + stairsHint
	default:
		status = fmt.Sprintf("寻找%s。", sealName(m.depth))
	}
	b.putClipped(1, 1, b.w-2, styleGreen, status)
}

func (a *App) drawMap(b *brush, x, y, w, h int, title string) {
	m := a.model
	l := m.level
	b.panel(x, y, w, h, depthBorder(m.depth), tcell.StyleDefault.Background(colMapBg).Foreground(colText), title)
	vw, vh := w-2, h-2
	if vw < 1 || vh < 1 {
		return
	}
	camX := cameraOrigin(m.player.X, vw, l.Width)
	camY := cameraOrigin(m.player.Y, vh, l.Height)
	ox, oy := x+1, y+1

	for sy := 0; sy < vh; sy++ {
		wy := camY + sy
		if wy < 0 || wy >= l.Height {
			continue
		}
		for sx := 0; sx < vw; sx++ {
			wx := camX + sx
			if wx < 0 || wx >= l.Width {
				continue
			}
			p := Pos{X: wx, Y: wy}
			i := l.index(p)
			gx := ox + sx
			gy := oy + sy
			visible := l.Visible[i]
			seen := l.Seen[i]

			style := depthFloorStyle(m.depth, visible)
			glyph := ""
			if visible {
				if l.tile(p) == TileWall {
					glyph = "▓"
					style = depthWallStyle(m.depth, true)
				} else {
					glyph = "·"
				}
			} else if seen {
				if l.tile(p) == TileWall {
					glyph = "▒"
					style = depthWallStyle(m.depth, false)
				}
			}

			if glyph != "" {
				b.put(gx, gy, style, glyph)
			}
			if p == l.Stairs && (visible || l.StairsKnown) {
				stairStyle := styleBase.Foreground(colAmber)
				if !visible {
					stairStyle = stairStyle.Dim(true)
				}
				b.put(gx, gy, stairStyle, ">")
			}

			if item := l.itemAt(p); item != nil && (visible || seen) {
				itemStyle := itemStyle(item.Kind)
				if !visible {
					itemStyle = itemStyle.Dim(true)
				}
				b.put(gx, gy, itemStyle, itemGlyph(item.Kind))
			}

			if enemy := l.enemyAt(p); enemy != nil && visible {
				enemyStyle := enemyStyle(enemy.Kind)
				if enemy.Stun > 0 {
					enemyStyle = enemyStyle.Dim(true)
				}
				b.put(gx, gy, enemyStyle, enemyGlyph(enemy.Kind))
			}

			if m.san <= 18 && !visible && seen && glyph == "" && glitchAt(wx, wy, m.turn) {
				b.put(gx, gy, styleBase.Foreground(colWhisper).Dim(true), "?")
			}
		}
	}

	px := ox + m.player.X - camX
	py := oy + m.player.Y - camY
	if px >= ox && px < ox+vw && py >= oy && py < oy+vh {
		playerStyle := styleBone
		if m.san <= 25 {
			playerStyle = playerStyle.Foreground(colWhisper)
		}
		b.put(px, py, playerStyle, "@")
	}
}

func (a *App) drawSidebar(b *brush, x, y, w, h int) {
	m := a.model
	b.panel(x, y, w, h, styleBorder, stylePanel, "调查员")
	b = &brush{screen: b.screen, w: b.w, h: y + h - 1}
	cx := x + 2
	cw := w - 4
	cy := y + 1

	barRow(b, cx, cy, cw, "生命", m.hp, StartHP, colRed)
	barRow(b, cx, cy+1, cw, "理智", maxInt(0, m.san), MaxSAN, colBlue)
	barRow(b, cx, cy+2, cw, "灯油", m.oil, MaxOil, colAmber)

	sealLine := "刻印 "
	for i := 0; i < TotalSeals; i++ {
		if i < m.seals {
			sealLine += "◈"
		} else {
			sealLine += "◇"
		}
	}

	cy += 3
	b.put(cx, cy, styleAmber, sealLine)
	cy++
	b.put(cx, cy, stylePanelDim, fmt.Sprintf("圣盐 ✦ %d   回合 %d", m.salt, m.turn))
	cy++
	b.put(cx, cy, stylePanelDim, fmt.Sprintf("方糖 ▫ %d   残页 ? %d", m.sugar, len(m.pages)))
	cy++
	if m.wardTurns > 0 {
		b.put(cx, cy, styleAmber, fmt.Sprintf("盐圈 ●●●  %d 回合", m.wardTurns))
		cy++
	}

	b.put(cx, cy, stylePanelDim, "图 例")
	b.put(cx+6, cy, stylePanelFaint, strings.Repeat("─", maxInt(0, cw-6)))
	cy++
	legend := []struct {
		glyph string
		name  string
		style tcell.Style
	}{
		{"@", "你", styleBone},
		{"◈", "刻印", styleAmber},
		{">", "阶梯", styleAmber},
		{"◍", "煤油", styleAmber},
		{"▫", "方糖", styleViolet},
		{"✦", "圣盐", styleBone},
		{"?", "残页", styleCyan},
		{"☨", "低语者", styleWhisper},
		{"ψ", "深潜者", styleGreen},
		{"≈", "无面者", styleRed},
	}
	for i, entry := range legend {
		col := i % 2
		row := i / 2
		lx := cx + col*(cw/2)
		b.put(lx, cy+row, entry.style, entry.glyph)
		b.put(lx+2, cy+row, stylePanelDim, entry.name)
	}
	cy += 5
	b.put(cx, cy, stylePanelDim, "操 作")
	b.put(cx+6, cy, stylePanelFaint, strings.Repeat("─", maxInt(0, cw-6)))
	cy++
	controls := []string{
		"WASD 移动  空格 等待",
		"F 撒盐 E 残页 C 方糖",
		"Enter 阶梯 Esc/Q 离开",
	}
	for _, line := range controls {
		if cy >= y+h-1 {
			break
		}
		b.putClipped(cx, cy, cw, stylePanelDim, line)
		cy++
	}
}

func (a *App) drawFooter(b *brush, y int, sidebar bool, rows int) {
	m := a.model
	if sidebar {
		b.put(1, y, styleFaint, strings.Repeat("─", b.w-2))
		b.put(2, y, styleDim, " 低语记录 ")
		b.right(y, styleFaint, fmt.Sprintf("刻印 %d/%d ", m.seals, TotalSeals))
	} else {
		drawCompactStats(b, y, m)
		switch {
		case m.wardTurns > 0 && b.w >= 52:
			b.right(y, styleAmber, fmt.Sprintf("盐圈 %d", m.wardTurns))
		case len(m.pages) > 0 && m.sugar > 0 && b.w >= 72:
			b.right(y, styleFaint, "E 残页  C 方糖  ? 手册")
		case len(m.pages) > 0 && b.w >= 72:
			b.right(y, styleFaint, "E 阅读残页  ? 手册")
		case len(m.pages) > 0 && b.w >= 60:
			b.right(y, styleFaint, "E 阅读  ? 手册")
		case m.sugar > 0 && b.w >= 60:
			b.right(y, styleFaint, "C 方糖  ? 手册")
		case b.w >= 72:
			b.right(y, styleFaint, "WASD 移动  F 撒盐  ? 手册")
		case b.w >= 52:
			b.right(y, styleFaint, "? 手册")
		}
	}
	if rows < 1 {
		return
	}
	drawLogs(b, m.messages, 2, y+1, b.w-4, rows)
}

func drawCompactStats(b *brush, y int, m *Model) {
	stats := []struct {
		text  string
		style tcell.Style
	}{
		{fmt.Sprintf("生命 %d", maxInt(0, m.hp)), styleRed},
		{fmt.Sprintf("理智 %d", maxInt(0, m.san)), styleBlue},
		{fmt.Sprintf("灯油 %d", m.oil), styleAmber},
		{fmt.Sprintf("盐 %d", m.salt), styleBone},
		{fmt.Sprintf("刻印 %d/%d", m.seals, TotalSeals), styleAmber},
	}
	available := b.w - 4
	gap := "  "
	width := 0
	for i, stat := range stats {
		width += uniseg.StringWidth(stat.text)
		if i > 0 {
			width += uniseg.StringWidth(gap)
		}
	}
	if width > available {
		gap = " "
		width -= len(stats) - 1
	}
	if width > available {
		stats = append(stats[:3], stats[4])
	}

	x := 2
	for i, stat := range stats {
		if i > 0 {
			x = b.putClipped(x, y, b.w-2-x, styleDim, gap)
		}
		x = b.putClipped(x, y, b.w-2-x, stat.style, stat.text)
	}
}

type logLine struct {
	text string
	tone Tone
}

func drawLogs(b *brush, messages []Message, x, y, width, rows int) {
	if width < 6 || rows < 1 {
		return
	}
	lines := make([]logLine, 0, rows)
	for i := len(messages) - 1; i >= 0 && len(lines) < rows; i-- {
		wrapped := wrapText(messages[i].Text, width-2)
		for j := len(wrapped) - 1; j >= 0 && len(lines) < rows; j-- {
			if wrapped[j] == "" {
				continue
			}
			lines = append(lines, logLine{text: wrapped[j], tone: messages[i].Tone})
		}
	}
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	for i, line := range lines {
		b.put(x, y+i, styleFaint, "› ")
		b.putClipped(x+2, y+i, width-2, toneStyle(line.tone), line.text)
	}
}

func toneStyle(tone Tone) tcell.Style {
	switch tone {
	case ToneGood:
		return styleGreen
	case ToneBad:
		return styleRed
	case ToneWhisper:
		return styleWhisper
	case ToneMystic:
		return styleCyan
	default:
		return styleDim
	}
}

func barRow(b *brush, x, y, width int, label string, value, maxValue int, color tcell.Color) {
	if width < 16 {
		return
	}
	b.put(x, y, stylePanelDim, label)
	barX := x + 5
	barW := width - 11
	if barW > 14 {
		barW = 14
	}
	if barW < 3 {
		barW = 3
	}
	filled := 0
	if maxValue > 0 {
		filled = value * barW / maxValue
	}
	if filled < 0 {
		filled = 0
	}
	if filled > barW {
		filled = barW
	}
	for i := 0; i < barW; i++ {
		if i < filled {
			b.put(barX+i, y, stylePanel.Foreground(color), "█")
		} else {
			b.put(barX+i, y, stylePanelFaint, "░")
		}
	}
	b.put(barX+barW+1, y, stylePanel, fmt.Sprintf("%3d", maxInt(0, value)))
}

func drawKV(b *brush, x, y, width int, key, value string, keyStyle, valueStyle tcell.Style) {
	keyW := 10
	if width < keyW+6 {
		keyW = minInt(width/2, 8)
	}
	b.putClipped(x, y, keyW, keyStyle, key)
	b.putClipped(x+keyW, y, maxInt(0, width-keyW-1), valueStyle, value)
}

func itemGlyph(kind ItemKind) string {
	switch kind {
	case ItemOil:
		return "◍"
	case ItemSugar:
		return "▫"
	case ItemSalt:
		return "✦"
	case ItemLore:
		return "?"
	case ItemSeal:
		return "◈"
	default:
		return "*"
	}
}

func itemStyle(kind ItemKind) tcell.Style {
	switch kind {
	case ItemOil:
		return styleAmber
	case ItemSugar:
		return styleViolet
	case ItemSalt:
		return styleBone
	case ItemLore:
		return styleCyan
	case ItemSeal:
		return styleAmber.Bold(true)
	default:
		return styleBase
	}
}

func enemyGlyph(kind EnemyKind) string {
	switch kind {
	case EnemyWhisperer:
		return "☨"
	case EnemyDeepOne:
		return "ψ"
	default:
		return "≈"
	}
}

func enemyStyle(kind EnemyKind) tcell.Style {
	switch kind {
	case EnemyWhisperer:
		return styleWhisper
	case EnemyDeepOne:
		return styleGreen
	default:
		return styleRed
	}
}

func cameraOrigin(player, view, world int) int {
	if world <= view {
		return -((view - world) / 2)
	}
	origin := player - view/2
	if origin < 0 {
		return 0
	}
	if origin+view > world {
		return world - view
	}
	return origin
}

func depthWallStyle(depth int, visible bool) tcell.Style {
	var color tcell.Color
	switch depth {
	case 1:
		color = tcell.NewHexColor(0x52646d)
	case 2:
		color = tcell.NewHexColor(0x536353)
	default:
		color = tcell.NewHexColor(0x5b4d6a)
	}
	style := tcell.StyleDefault.Background(colMapBg).Foreground(color)
	if !visible {
		style = style.Dim(true)
	}
	return style
}

func depthFloorStyle(depth int, visible bool) tcell.Style {
	var color tcell.Color
	switch depth {
	case 1:
		color = tcell.NewHexColor(0x727d75)
	case 2:
		color = tcell.NewHexColor(0x687760)
	default:
		color = tcell.NewHexColor(0x71647e)
	}
	style := tcell.StyleDefault.Background(colMapBg).Foreground(color)
	if !visible {
		style = style.Dim(true)
	}
	return style
}

func depthBorder(depth int) tcell.Style {
	color := colFaint
	switch depth {
	case 2:
		color = colGreen
	case 3:
		color = colViolet
	}
	return tcell.StyleDefault.Background(colBg).Foreground(color).Dim(true)
}

func glitchAt(x, y, turn int) bool {
	h := x*73 + y*131 + turn*17
	if h < 0 {
		h = -h
	}
	return h%79 == 0
}

