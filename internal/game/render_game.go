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
	l := computeLayout(b.w, b.h)

	a.drawHeader(b, l)
	floor := floorInfoFor(m.depth)
	title := fmt.Sprintf(" 第%s层 · %s ", chineseNumber(m.depth), floor.Name)
	a.drawMap(b, l, title)
	if l.tier != tierCompact {
		a.drawSidebar(b, l)
	}
	a.drawLogPanel(b, l)
}

func (a *App) drawHeader(b *brush, l screenLayout) {
	m := a.model
	brand := styleGold
	if m.flash > 0 {
		brand = styleBlood
	}
	b.put(1, 0, brand, "◈ 深渊回响")
	if b.w > 78 {
		b.put(1+uniseg.StringWidth("◈ 深渊回响"), 0, styleFaint, "  //  ECHOES OF THE ABYSS")
	}
	floor := floorInfoFor(m.depth)
	b.right(0, styleCyan.Dim(true), fmt.Sprintf("第%s层 · %s ", chineseNumber(m.depth), floor.Name))

	if l.tier == tierCompact {
		drawCompactStats(b, 1, m)
		return
	}

	status, statusStyle := a.statusLine()
	if b.w > 72 {
		right := fmt.Sprintf("回合 %d  ·  灯油 %d/%d", m.turn, m.oil, MaxOil)
		if m.wardTurns > 0 {
			right = fmt.Sprintf("盐圈 %d  ·  灯油 %d/%d", m.wardTurns, m.oil, MaxOil)
		}
		rightW := uniseg.StringWidth(right) + 2
		b.putClipped(1, 1, b.w-2-rightW, statusStyle, status)
		b.right(1, styleFaint, right)
		return
	}
	b.putClipped(1, 1, b.w-2, statusStyle, status)
}

func (a *App) statusLine() (string, tcell.Style) {
	m := a.model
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
	if m.player != m.level.Stairs && m.level.tile(m.player) == TileAltar {
		return "你站在黑曜石祭坛上。按 Enter 交易。", styleViolet.Bold(true)
	}
	switch {
	case m.player == m.level.Stairs && gate && m.seals == TotalSeals:
		return "你站在潮汐之门前。按 Enter 做出选择。", styleGold
	case m.player == m.level.Stairs && gate:
		return fmt.Sprintf("潮汐之门还缺%s。", sealName(m.depth)), styleRed
	case m.player == m.level.Stairs && m.level.SealTaken:
		return "你站在阶梯上。按 Enter 下潜。", styleGreen
	case m.player == m.level.Stairs:
		return fmt.Sprintf("盐晶封住了阶梯。还需要%s。", sealName(m.depth)), styleRed
	case gate && m.seals == TotalSeals:
		return "三枚刻印归位。" + gateHint, styleCyan
	case gate:
		return gateHint, styleDim
	case m.level.SealTaken:
		return "封印已松动。" + stairsHint, styleGreen
	default:
		return fmt.Sprintf("寻找%s。", sealName(m.depth)), styleDim
	}
}

func (a *App) drawMap(b *brush, l screenLayout, title string) {
	m := a.model
	lv := m.level
	border := depthBorder(m.depth)
	if m.san <= 25 {
		border = styleBase.Foreground(colWhisper).Dim(true)
	}
	if m.flash > 0 {
		border = styleRed.Bold(true)
	}
	b.panel(l.mapX, l.mapY, l.mapW, l.mapH, border, tcell.StyleDefault.Background(colMapBg).Foreground(colText), title)
	vw, vh := l.mapW-2, l.mapH-2
	if vw < 1 || vh < 1 {
		return
	}
	camX := cameraOrigin(m.player.X, vw, lv.Width)
	camY := cameraOrigin(m.player.Y, vh, lv.Height)
	ox, oy := l.mapX+1, l.mapY+1
	radius := m.lightRadius()
	corrupt := []string{"§", "¤", "‡", "†", "¶", "Ø", "Æ", "¥"}

	for sy := 0; sy < vh; sy++ {
		wy := camY + sy
		if wy < 0 || wy >= lv.Height {
			continue
		}
		for sx := 0; sx < vw; sx++ {
			wx := camX + sx
			if wx < 0 || wx >= lv.Width {
				continue
			}
			p := Pos{X: wx, Y: wy}
			i := lv.index(p)
			gx := ox + sx
			gy := oy + sy
			visible := lv.Visible[i]
			seen := lv.Seen[i]
			dist := maxInt(absInt(wx-m.player.X), absInt(wy-m.player.Y))
			far := visible && dist >= radius-1 && dist > 2

			style := depthFloorStyle(m.depth, visible)
			glyph := "·"
			tile := lv.tile(p)
			if visible {
				switch tile {
				case TileWall:
					glyph = "▓"
					style = depthWallStyle(m.depth, true)
				case TileDoorClosed:
					glyph = "+"
					style = styleBase.Foreground(colAmber)
				case TileDoorOpen:
					glyph = "/"
					style = styleBase.Foreground(colDim)
				case TileWater:
					glyph = "~"
					style = styleBase.Foreground(colWater)
				case TileAltar:
					glyph = "&"
					style = styleBase.Foreground(colViolet).Bold(true)
				}
			} else if seen {
				switch tile {
				case TileWall:
					glyph = "▒"
					style = depthWallStyle(m.depth, false)
				case TileDoorClosed:
					glyph = "+"
					style = styleBase.Foreground(colAmber).Dim(true)
				case TileDoorOpen:
					glyph = "/"
					style = styleBase.Foreground(colDim).Dim(true)
				case TileWater:
					glyph = "~"
					style = styleBase.Foreground(colWater).Dim(true)
				case TileAltar:
					glyph = "&"
					style = styleBase.Foreground(colViolet).Dim(true)
				default:
					glyph = ""
				}
			} else {
				glyph = ""
			}
			if far && glyph != "" {
				style = style.Dim(true)
			}
			if visible && m.san <= 25 && lv.tile(p) == TileWall && glitchAt(wx, wy, m.turn) {
				glyph = corrupt[positiveMod(int64(wx*31+wy*17), int64(len(corrupt)))]
				style = styleBase.Foreground(colWhisper).Dim(true)
			}
			if !visible && m.san <= 30 && seen && glyph == "" && glitchAt(wx, wy, m.turn) {
				glyph = corrupt[positiveMod(int64(wx*31+wy*17), int64(len(corrupt)))]
				style = styleBase.Foreground(colWhisper).Dim(true)
			}
			if glyph != "" {
				b.put(gx, gy, style, glyph)
			}
		}
	}

	if m.wardTurns > 0 {
		ring := styleBase.Foreground(colGreen).Dim(true)
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}
				wp := Pos{X: m.player.X + dx, Y: m.player.Y + dy}
				if !lv.walkable(wp) || !lv.Visible[lv.index(wp)] {
					continue
				}
				gx := ox + wp.X - camX
				gy := oy + wp.Y - camY
				if gx >= ox && gx < ox+vw && gy >= oy && gy < oy+vh {
					b.put(gx, gy, ring, "·")
				}
			}
		}
	}

	for _, item := range lv.Items {
		visible := lv.Visible[lv.index(item.Pos)]
		seen := lv.Seen[lv.index(item.Pos)]
		if !visible && !seen {
			continue
		}
		gx := ox + item.Pos.X - camX
		gy := oy + item.Pos.Y - camY
		if gx < ox || gx >= ox+vw || gy < oy || gy >= oy+vh {
			continue
		}
		style := itemStyle(item.Kind)
		if !visible {
			style = style.Dim(true)
		}
		b.put(gx, gy, style, itemGlyph(item.Kind))
	}

	if p := lv.Stairs; lv.Visible[lv.index(p)] || lv.StairsKnown {
		gx := ox + p.X - camX
		gy := oy + p.Y - camY
		if gx >= ox && gx < ox+vw && gy >= oy && gy < oy+vh {
			style := styleGold
			if !lv.Visible[lv.index(p)] {
				style = styleAmber.Dim(true)
			}
			b.put(gx, gy, style, ">")
		}
	}

	for _, enemy := range lv.Enemies {
		if !lv.Visible[lv.index(enemy.Pos)] {
			continue
		}
		gx := ox + enemy.Pos.X - camX
		gy := oy + enemy.Pos.Y - camY
		if gx < ox || gx >= ox+vw || gy < oy || gy >= oy+vh {
			continue
		}
		style := enemyStyle(enemy.Kind)
		dist := manhattan(m.player, enemy.Pos)
		if enemy.Stun > 0 {
			style = style.Dim(true)
		} else if enemy.Alert && dist <= 1 {
			style = styleBase.Foreground(colBone).Background(colBlood).Bold(true)
		} else if enemy.Alert {
			style = style.Bold(true)
		}
		b.put(gx, gy, style, enemyGlyph(enemy.Kind))
	}

	px := ox + m.player.X - camX
	py := oy + m.player.Y - camY
	if px >= ox && px < ox+vw && py >= oy && py < oy+vh {
		playerStyle := styleGold
		if m.san <= 25 {
			playerStyle = styleBase.Foreground(colWhisper).Bold(true)
		}
		b.put(px, py, playerStyle, "@")
	}
}

func (a *App) drawSidebar(b *brush, l screenLayout) {
	m := a.model
	b.panel(l.sideX, l.sideY, l.sideW, l.sideH, styleBorder, stylePanel, "◈ 调查员")
	cb := &brush{screen: b.screen, w: b.w, h: l.sideY + l.sideH - 1}
	cx := l.sideX + 2
	cw := l.sideW - 4
	cy := l.sideY + 1
	bottom := l.sideY + l.sideH - 1

	put := func(style tcell.Style, text string) bool {
		if cy >= bottom {
			return false
		}
		cb.putClipped(cx, cy, cw, style, text)
		cy++
		return true
	}
	blank := func() { cy++ }

	if !put(stylePanelGold, "深度 "+depthPips(m.depth)) {
		return
	}

	barRow(cb, cx, cy, cw, "生命", m.hp, m.maxHP, colRed)
	cy++
	barRow(cb, cx, cy, cw, "理智", maxInt(0, m.san), MaxSAN, colBlue)
	cy++
	oilColor := colAmber
	if !m.lampOn {
		oilColor = colBone
	}
	barRow(cb, cx, cy, cw, "灯油", m.oil, MaxOil, oilColor)
	cy++

	sealLine := "刻印 "
	for i := 0; i < TotalSeals; i++ {
		if i < m.seals {
			sealLine += "◈"
		} else {
			sealLine += "◇"
		}
	}
	if !put(stylePanelGold, sealLine) {
		return
	}
	if !put(stylePanelDim, fmt.Sprintf("方糖 ▫ %d", m.sugar)) {
		return
	}
	if !put(stylePanelDim, fmt.Sprintf("圣盐 ✦ %d", m.salt)) {
		return
	}
	if !put(stylePanelDim, fmt.Sprintf("残页 ? %d", len(m.pages))) {
		return
	}
	if !put(stylePanelGold, fmt.Sprintf("回合 %d", m.turn)) {
		return
	}
	if m.wardTurns > 0 {
		put(stylePanelCyan, fmt.Sprintf("盐圈 ● %d 回合", m.wardTurns))
	}
	blank()

	if cy+2 < bottom {
		put(stylePanelGold, "─ 异界威胁 ─")
		shown := 0
		for _, enemy := range m.level.Enemies {
			if shown >= 3 || cy >= bottom-1 {
				break
			}
			if !m.level.Visible[m.level.index(enemy.Pos)] {
				continue
			}
			state := "游荡"
			style := enemyStyle(enemy.Kind)
			switch {
			case enemy.Stun > 0:
				state = "停顿"
				style = stylePanelDim
			case enemy.Alert:
				state = "追猎"
				style = stylePanelRed
			}
			put(style, fmt.Sprintf("%s %s  %s", enemyGlyph(enemy.Kind), enemyName(enemy.Kind), state))
			shown++
		}
		if shown == 0 {
			put(stylePanelDim, "灯影之外，暂无活物。")
		}
		blank()
	}

	if cy+2 < bottom {
		put(stylePanelDim, "WASD 移动  空格 等待")
		put(stylePanelDim, "T 提灯  F 撒盐  E 残页")
		put(stylePanelDim, "C 方糖  ? 手册  Esc")
	}
}

func (a *App) drawLogPanel(b *brush, l screenLayout) {
	m := a.model
	border := styleBorder
	if m.san <= 25 {
		border = styleBase.Foreground(colWhisper).Dim(true)
	}
	if m.flash > 0 {
		border = styleRed
	}
	b.panel(l.logX, l.logY, l.logW, l.logH, border, stylePanel, "低语记录 // WHISPERS")
	label := fmt.Sprintf("声 %d  刻印 %d/%d ", m.noise, m.seals, TotalSeals)
	labelW := uniseg.StringWidth(label)
	if start := l.logX + l.logW - 1 - labelW; start > l.logX+2 {
		b.put(start, l.logY, styleFaint, label)
	}
	drawLogs(b, m.messages, l.logX+2, l.logY+1, l.logW-4, l.logRows)
}

func drawCompactStats(b *brush, y int, m *Model) {
	oilStyle := styleAmber
	if !m.lampOn {
		oilStyle = styleBone
	}
	stats := []struct {
		text  string
		style tcell.Style
	}{
		{fmt.Sprintf("生命 %d", maxInt(0, m.hp)), styleRed},
		{fmt.Sprintf("理智 %d", maxInt(0, m.san)), styleBlue},
		{fmt.Sprintf("灯油 %d/%d", m.oil, MaxOil), oilStyle},
		{fmt.Sprintf("盐 %d", m.salt), styleBone},
		{fmt.Sprintf("刻印 %d/%d", m.seals, TotalSeals), styleGold},
	}
	available := b.w - 2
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

	x := 1
	for i, stat := range stats {
		if i > 0 {
			x = b.putClipped(x, y, b.w-1-x, styleDim, gap)
		}
		x = b.putClipped(x, y, b.w-1-x, stat.style, stat.text)
	}
}

type logLine struct {
	prefix string
	text   string
	tone   Tone
}

func drawLogs(b *brush, messages []Message, x, y, width, rows int) {
	if width < 10 || rows < 1 {
		return
	}
	prefixW := 7
	textW := width - prefixW - 1
	if textW < 8 {
		prefixW = 0
		textW = width
	}
	lines := make([]logLine, 0, rows)
	for i := len(messages) - 1; i >= 0 && len(lines) < rows; i-- {
		wrapped := wrapText(messages[i].Text, textW)
		for j := len(wrapped) - 1; j >= 0 && len(lines) < rows; j-- {
			if wrapped[j] == "" {
				continue
			}
			prefix := strings.Repeat(" ", prefixW)
			if j == 0 && prefixW > 0 {
				prefix = fmt.Sprintf("[T%03d] ", messages[i].Turn)
			}
			lines = append(lines, logLine{prefix: prefix, text: wrapped[j], tone: messages[i].Tone})
		}
	}
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	for i, line := range lines {
		if prefixW > 0 {
			b.put(x, y+i, styleFaint, line.prefix)
		}
		b.putClipped(x+prefixW, y+i, textW, toneStyle(line.tone), line.text)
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
		return styleGold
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

func enemyName(kind EnemyKind) string {
	switch kind {
	case EnemyWhisperer:
		return "低语者"
	case EnemyDeepOne:
		return "深潜者"
	default:
		return "无面者"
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
		color = tcell.NewHexColor(0x536b79)
	case 2:
		color = tcell.NewHexColor(0x536b55)
	default:
		color = tcell.NewHexColor(0x635379)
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
		color = tcell.NewHexColor(0x7a8a84)
	case 2:
		color = tcell.NewHexColor(0x708764)
	default:
		color = tcell.NewHexColor(0x7d6a90)
	}
	style := tcell.StyleDefault.Background(colMapBg).Foreground(color)
	if !visible {
		style = style.Dim(true)
	}
	return style
}

func depthBorder(depth int) tcell.Style {
	color := colCyan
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
