package game

type layoutTier int

const (
	tierWide layoutTier = iota
	tierMedium
	tierCompact
)

type screenLayout struct {
	tier layoutTier

	mapX, mapY, mapW, mapH     int
	sideX, sideY, sideW, sideH int
	logX, logY, logW, logH     int
	logRows                    int
}

func computeLayout(w, h int) screenLayout {
	l := screenLayout{mapX: 1, mapY: 2}
	switch {
	case w >= 88 && h >= 26:
		l.tier = tierWide
		l.sideW = 28
		if w >= 118 {
			l.sideW = 32
		}
		l.logH = 10
	case w >= 72 && h >= 22:
		l.tier = tierMedium
		l.sideW = 26
		l.logH = 8
	default:
		l.tier = tierCompact
		l.logH = 7
	}
	l.logX = 1
	l.logW = w - 2
	l.logY = h - l.logH
	l.logRows = l.logH - 2
	l.mapH = h - l.mapY - l.logH
	if l.tier == tierCompact {
		l.mapW = w - 2
	} else {
		l.mapW = w - l.sideW - 3
		l.sideX = l.mapX + l.mapW + 1
		l.sideY = l.mapY
		l.sideH = l.mapH
	}
	return l
}

// NormalizeView keeps scroll and menu positions valid for the current viewport.
// Drawing code only reads these values; it never writes them back.
func (m *Model) NormalizeView(w, h int) {
	if w < 46 || h < 16 {
		return
	}

	items := titleMenuItems(m)
	m.menuIndex = clampInt(m.menuIndex, 0, len(items)-1)

	if m.phase == PhaseIntro {
		_, _, boxW, boxH := introBox(w, h)
		lines := introLines(boxW-6, h < 22)
		viewH := maxInt(1, boxH-4)
		maxScroll := maxInt(0, len(lines)-viewH)
		m.introScroll = clampInt(m.introScroll, 0, maxScroll)
	}

	if m.phase == PhaseEnding && m.ending != nil {
		_, _, boxW, boxH := endingBox(w, h)
		rows := endingRows(m, boxW, styleGold)
		contentRows := maxInt(1, boxH-4)
		maxScroll := maxInt(0, len(rows)-contentRows)
		m.endScroll = clampInt(m.endScroll, 0, maxScroll)
	}

	if m.modal != nil && m.modal.Kind == ModalHelp {
		_, _, boxW, boxH := helpBox(w, h)
		lines := helpLines(boxW - 4)
		contentRows := maxInt(1, boxH-3)
		pages := (len(lines) + contentRows - 1) / contentRows
		if pages < 1 {
			pages = 1
		}
		m.helpPage = clampInt(m.helpPage, 0, pages-1)
	}
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func depthPips(depth int) string {
	pips := make([]rune, 0, TotalSeals)
	for i := 1; i <= TotalSeals; i++ {
		if i <= depth {
			pips = append(pips, '●')
		} else {
			pips = append(pips, '○')
		}
	}
	return string(pips)
}
