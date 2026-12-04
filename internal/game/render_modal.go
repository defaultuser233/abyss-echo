package game

import (
	"strings"

	"github.com/rivo/uniseg"
)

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
	boxW := minInt(b.w-4, bodyWidth+6)
	x := (b.w - boxW) / 2
	wrapWidth := boxW - 6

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
	b.panelDouble(x, y, boxW, boxH, styleModalAmber.Dim(true), styleModalBg, m.modal.Title)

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
			marker := "  "
			style := styleModalDim
			if i == m.modal.Selected {
				marker = "▸ "
				style = styleModalBone
			}
			b.putClipped(x+3, lineY, wrapWidth, style, marker+option.Label)
			lineY++
		}
	}
	if m.modal.Footer != "" {
		b.center(y+boxH-2, styleModalDim, m.modal.Footer)
	}
}

func (a *App) drawHelp(b *brush) {
	b.fill(styleBase)
	drawStars(b, a.model.seed+31, b.h-3)
	boxW := minInt(92, b.w-4)
	boxH := minInt(24, b.h-2)
	x := (b.w - boxW) / 2
	y := (b.h - boxH) / 2
	b.panelDouble(x, y, boxW, boxH, styleModalAmber.Dim(true), styleModalBg, "调查手册 // FIELD NOTES")

	innerX := x + 3
	innerW := boxW - 6
	contentBottom := y + boxH - 2
	cb := &brush{screen: b.screen, w: b.w, h: contentBottom}
	cy := y + 2
	cb.center(cy, styleModalBone, "你无法杀死它们。你只能活到天亮。")
	cy += 2

	if innerW >= 66 && boxH >= 20 {
		leftW := 30
		gap := 4
		rightX := innerX + leftW + gap
		rightW := innerW - leftW - gap

		cb.put(innerX, cy, styleModalAmber, "行 动")
		cb.put(rightX, cy, styleModalAmber, "物品与符号")
		cb.put(innerX+10, cy, styleModalFaint, strings.Repeat("─", maxInt(0, leftW-10)))
		cb.put(rightX+12, cy, styleModalFaint, strings.Repeat("─", maxInt(0, rightW-12)))
		cy++

		controls := [][2]string{
			{"移动", "WASD / 方向键"},
			{"等待", "空格"},
			{"撒盐", "F（6 回合免伤）"},
			{"阅读", "E（消耗一页残页）"},
			{"食用", "C（消耗一块方糖）"},
			{"互动", "Enter（站在阶梯上）"},
			{"手册", "?"},
			{"离开", "Q / Esc（游戏中二次确认）"},
		}
		items := [][2]string{
			{"◈ 刻印", "每层一枚，三枚开门"},
			{"◍ 煤油", "恢复照明；耗尽会损理智"},
			{"▫ 方糖", "拾取后按 C 食用：+20 理智"},
			{"✦ 圣盐", "F 撒盐：6 回合免伤"},
			{"? 残页", "E 阅读：揭示阶梯，-6 理智"},
		}
		rows := maxInt(len(controls), len(items))
		for i := 0; i < rows; i++ {
			if i < len(controls) {
				drawKV(cb, innerX, cy+i, leftW, controls[i][0], controls[i][1], styleModalDim, styleModalBg)
			}
			if i < len(items) {
				drawKV(cb, rightX, cy+i, rightW, items[i][0], items[i][1], styleModalAmber, styleModalDim)
			}
		}
		cy += rows + 1

		cb.put(innerX, cy, styleModalAmber, "存 在")
		cb.put(innerX+10, cy, styleModalFaint, strings.Repeat("─", maxInt(0, innerW-10)))
		cy++
		enemies := [][2]string{
			{"☨ 低语者", "缓慢，主要灼烧理智。"},
			{"ψ 深潜者", "紧追不舍，主要撕咬生命。"},
			{"≈ 无面者", "靠近时理智会迅速崩塌。"},
		}
		for i, enemy := range enemies {
			drawKV(cb, innerX, cy+i, innerW, enemy[0], enemy[1], styleModalWhisper, styleModalDim)
		}
		cy += len(enemies) + 1
	} else {
		lines := []string{
			"移动 WASD/方向键   等待 空格",
			"撒盐 F 盐圈6回合   阅读 E 残页",
			"食用 C 方糖        手册 ?",
			"互动 Enter       离开 Q/Esc",
			"◈ 刻印 每层一枚，集齐三枚开门",
			"◍ 煤油 照明 / ▫ 方糖 C食用+20",
			"✦ 圣盐 6回合免伤  ? 残页 E阅读",
			"☨ 低语者  ψ 深潜者  ≈ 无面者",
		}
		for _, line := range lines {
			cb.putClipped(innerX, cy, innerW, styleModalDim, line)
			cy++
		}
		cy++
	}

	if cy < contentBottom-1 {
		cb.put(innerX, cy, styleModalRed, "不要战斗。不要凝视。不要回应。")
		cy++
		cb.putClipped(innerX, cy, innerW, styleModalDim, "灯油会耗尽，理智会崩塌；刻印不会等你。")
		cy++
		if cy < contentBottom {
			cb.putClipped(innerX, cy, innerW, styleModalDim, "残页拾取后不会自动使用：按 E 阅读，才会揭示阶梯并扣除理智。")
			cy++
		}
		if cy < contentBottom {
			cb.putClipped(innerX, cy, innerW, styleModalDim, "盐圈持续 6 回合：期间不会受伤，也能直接穿过怪物。")
			cy++
		}
		if cy < contentBottom {
			cb.putClipped(innerX, cy, innerW, styleModalDim, "刻印不显方位：走近才看得见。阶梯要靠残页或亲眼看见才知道。")
			cy++
		}
		if cy < contentBottom {
			cb.putClipped(innerX, cy, innerW, styleModalDim, "敌人追三步歇一步：趁它停下时拉开距离。")
			cy++
		}
		if cy < contentBottom {
			cb.putClipped(innerX, cy, innerW, styleModalDim, "潮汐之门前用 ↑↓ 选择，Enter 确认。")
		}
	}
	b.center(y+boxH-2, styleModalDim, a.model.modal.Footer)
}

