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
