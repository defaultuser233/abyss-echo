package game

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type helpLine struct {
	text  string
	style tcell.Style
}

func helpBox(w, h int) (x, y, boxW, boxH int) {
	boxW = minInt(88, w-4)
	boxH = minInt(28, h-4)
	x = (w - boxW) / 2
	y = (h - boxH) / 2
	if h < 22 || w < 72 {
		boxW, boxH, x, y = w, h, 0, 0
	}
	return
}

func helpLines(innerW int) []helpLine {
	var lines []helpLine
	add := func(style tcell.Style, text string) {
		for _, wrapped := range wrapText(text, innerW) {
			lines = append(lines, helpLine{text: wrapped, style: style})
		}
	}
	add(styleModalCyan, "你无法杀死它们。你只能活到天亮。")
	add(styleModalDim, "")
	add(styleModalGold, "◆ 行 动")
	add(styleModalDim, "移动 / 近战   WASD / 方向键")
	add(styleModalDim, "等待一回合    空格 / .")
	add(styleModalDim, "撒盐          F（6 回合免伤）")
	add(styleModalDim, "阅读残页      E（-6 理智，揭示阶梯）")
	add(styleModalDim, "食用方糖      C（+20 理智）")
	add(styleModalDim, "提灯          T（熄灯潜行，掉理智）")
	add(styleModalDim, "互动          Enter（阶梯 / 祭坛）")
	add(styleModalDim, "调查手册      ? 或 H")
	add(styleModalDim, "中断调查      Esc（可保存并返回标题）")
	add(styleModalDim, "")
	add(styleModalGold, "◆ 物 品 与 符 号")
	add(styleModalDim, "◈ 刻印   每层一枚，集齐三枚打开潮汐之门")
	add(styleModalDim, "◍ 煤油   恢复照明；耗尽后黑暗会侵蚀理智")
	add(styleModalDim, "▫ 方糖   拾取后按 C 食用，恢复 20 理智")
	add(styleModalDim, "✦ 圣盐   F 撒盐，生成 6 回合免伤盐圈")
	add(styleModalDim, "? 残页   拾取后按 E 阅读，揭示阶梯方位")
	add(styleModalDim, "& 祭坛   献上 10 最大生命，换取 40 灯油")
	add(styleModalDim, "~ 黑水   涉水会发出更大的噪音")
	add(styleModalDim, "+ 木门   撞开需要一回合，也会惊动敌人")
	add(styleModalDim, "")
	add(styleModalGold, "◆ 存 在")
	add(styleModalWhisper, "☨ 低语者   缓慢，主要灼烧理智。")
	add(styleModalWhisper, "ψ 深潜者   紧追不舍，主要撕咬生命。")
	add(styleModalWhisper, "≈ 无面者   靠近时理智会迅速崩塌。")
	add(styleModalDim, "")
	add(styleModalGold, "◆ 生 存 法 则")
	add(styleModalRed, "· 不要战斗。不要凝视。不要回应。")
	add(styleModalDim, "· 熄灯后视野只剩 2 格，但敌人更难发现你；黑暗会持续侵蚀理智。")
	add(styleModalDim, "· 移动、涉水、开门、撒盐都会发出噪音；敌人会循声追踪。")
	add(styleModalDim, "· 灯油会耗尽，理智会崩塌；刻印不会等你。")
	add(styleModalDim, "· 残页不会自动使用：按 E 阅读才会揭示阶梯并扣除理智。")
	add(styleModalDim, "· 盐圈持续 6 回合：期间不会受伤，也能直接穿过怪物。")
	add(styleModalDim, "· 刻印不显方位：走近才看得见。阶梯要靠残页或亲眼看见才知道。")
	add(styleModalDim, "· 敌人追三步歇一步：趁它停下时拉开距离。")
	add(styleModalDim, "· 潮汐之门前用 ↑↓ 选择，Enter 确认。")
	return lines
}

func (a *App) drawModal(b *brush) {
	m := a.model
	if m.modal == nil {
		return
	}
	b.fill(styleBase)
	drawStars(b, m.seed+int64(m.turn)+19, b.h-4)
	bodyWidth := 0
	for _, line := range m.modal.Lines {
		bodyWidth = maxInt(bodyWidth, uniseg.StringWidth(line))
	}
	for _, option := range m.modal.Options {
		bodyWidth = maxInt(bodyWidth, uniseg.StringWidth(option.Label)+4)
	}
	bodyWidth = minInt(68, maxInt(38, bodyWidth))
	boxW := minInt(b.w-4, bodyWidth+8)
	x := (b.w - boxW) / 2
	wrapWidth := boxW - 8

	var lines []string
	for _, line := range m.modal.Lines {
		if line == "" {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, wrapText(line, wrapWidth)...)
	}
	optionRows := 0
	if len(m.modal.Options) > 0 {
		optionRows = len(m.modal.Options) + 1
	}
	maxLines := b.h - 8 - optionRows
	if maxLines < 1 {
		maxLines = 1
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	boxH := len(lines) + optionRows + 5
	if boxH > b.h-2 {
		boxH = b.h - 2
	}
	y := (b.h - boxH) / 2
	b.panelDouble(x, y, boxW, boxH, styleBorderWarm, styleModalBg, m.modal.Title)

	lineY := y + 2
	for _, line := range lines {
		style := styleModalBg
		if strings.HasPrefix(line, "「") {
			style = styleModalWhisper
		}
		b.putClipped(x+3, lineY, wrapWidth, style, line)
		lineY++
	}
	if optionRows > 0 {
		lineY++
		for i, option := range m.modal.Options {
			if i == m.modal.Selected {
				selected := tcell.StyleDefault.Background(colGold).Foreground(colBg).Bold(true)
				b.putClipped(x+3, lineY, wrapWidth, selected, " ▸ "+option.Label+" ")
			} else {
				b.putClipped(x+3, lineY, wrapWidth, styleModalDim, "   "+option.Label)
			}
			lineY++
		}
	}
	if m.modal.Footer != "" {
		b.centerIn(x, boxW, y+boxH-2, styleModalGold, m.modal.Footer)
	}
}

func (a *App) drawHelp(b *brush) {
	m := a.model
	b.fill(styleBase)
	drawStars(b, m.seed+31, b.h-3)

	x, y, boxW, boxH := helpBox(b.w, b.h)
	b.panelDouble(x, y, boxW, boxH, styleBorderWarm, styleModalBg, "调查手册 // FIELD NOTES")

	innerW := boxW - 4
	contentTop := y + 1
	contentRows := maxInt(1, boxH-3)
	lines := helpLines(innerW)

	pages := (len(lines) + contentRows - 1) / contentRows
	if pages < 1 {
		pages = 1
	}
	page := m.helpPage
	if page >= pages {
		page = pages - 1
	}
	if page < 0 {
		page = 0
	}
	start := page * contentRows
	for i := 0; i < contentRows && start+i < len(lines); i++ {
		line := lines[start+i]
		b.putClipped(x+2, contentTop+i, innerW, line.style, line.text)
	}

	footer := fmt.Sprintf("第 %d/%d 页   ↑↓ 翻页   Enter / Esc 关闭", page+1, pages)
	if boxW < 56 {
		footer = fmt.Sprintf("%d/%d 页  ↑↓ 翻页  Enter 关闭", page+1, pages)
	}
	b.centerIn(x, boxW, y+boxH-2, styleModalGold, footer)
}
