package game

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestGeneratedLevelsAreReachable(t *testing.T) {
	for depth := 1; depth <= 3; depth++ {
		for seed := int64(1); seed <= 30; seed++ {
			level := GenerateLevel(depth, rand.New(rand.NewSource(seed)))
			dist := level.distanceField(level.Start)
			if dist[level.index(level.Stairs)] < 0 {
				t.Fatalf("depth %d seed %d: stairs unreachable", depth, seed)
			}
			positions := map[Pos]bool{}
			seals := 0
			for _, item := range level.Items {
				if !level.walkable(item.Pos) {
					t.Fatalf("depth %d seed %d: item on wall at %+v", depth, seed, item.Pos)
				}
				if dist[level.index(item.Pos)] < 0 {
					t.Fatalf("depth %d seed %d: item unreachable at %+v", depth, seed, item.Pos)
				}
				if positions[item.Pos] {
					t.Fatalf("depth %d seed %d: duplicate item at %+v", depth, seed, item.Pos)
				}
				positions[item.Pos] = true
				if item.Kind == ItemSeal {
					seals++
				}
			}
			if seals != 1 {
				t.Fatalf("depth %d seed %d: got %d seals, want 1", depth, seed, seals)
			}
			if level.Altar == (Pos{}) || !level.walkable(level.Altar) {
				t.Fatalf("depth %d seed %d: invalid altar at %+v", depth, seed, level.Altar)
			}
			for _, enemy := range level.Enemies {
				if !level.walkable(enemy.Pos) {
					t.Fatalf("depth %d seed %d: enemy on wall at %+v", depth, seed, enemy.Pos)
				}
				if dist[level.index(enemy.Pos)] < 0 {
					t.Fatalf("depth %d seed %d: enemy unreachable at %+v", depth, seed, enemy.Pos)
				}
			}
		}
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	a := GenerateLevel(2, rand.New(rand.NewSource(99)))
	b := GenerateLevel(2, rand.New(rand.NewSource(99)))
	if a.Start != b.Start || a.Stairs != b.Stairs {
		t.Fatal("start or stairs differ for the same seed")
	}
	for i := range a.Tiles {
		if a.Tiles[i] != b.Tiles[i] {
			t.Fatalf("tile %d differs for the same seed", i)
		}
	}
	if len(a.Items) != len(b.Items) || len(a.Enemies) != len(b.Enemies) {
		t.Fatal("entity counts differ for the same seed")
	}
	for i := range a.Items {
		if a.Items[i].Kind != b.Items[i].Kind || a.Items[i].Pos != b.Items[i].Pos {
			t.Fatalf("item %d differs for the same seed", i)
		}
	}
	for i := range a.Enemies {
		if a.Enemies[i].Kind != b.Enemies[i].Kind || a.Enemies[i].Pos != b.Enemies[i].Pos {
			t.Fatalf("enemy %d differs for the same seed", i)
		}
	}
}

func TestFieldOfViewBlockedByWall(t *testing.T) {
	level := newLevel(1)
	for _, x := range []int{1, 2, 4, 5, 6} {
		level.carve(Pos{X: x, Y: 2})
	}
	origin := Pos{X: 1, Y: 2}
	wall := Pos{X: 3, Y: 2}
	target := Pos{X: 5, Y: 2}
	level.ComputeFOV(origin, 8)

	if !level.Visible[level.index(origin)] {
		t.Fatal("origin should be visible")
	}
	if !level.Visible[level.index(wall)] {
		t.Fatal("the blocking wall itself should be visible")
	}
	if level.Visible[level.index(target)] {
		t.Fatal("target behind a wall should not be visible")
	}
}

func TestDirectionNames(t *testing.T) {
	from := Pos{X: 5, Y: 5}
	cases := []struct {
		to   Pos
		want string
	}{
		{Pos{X: 5, Y: 5}, "脚下"},
		{Pos{X: 5, Y: 1}, "北方"},
		{Pos{X: 9, Y: 5}, "东方"},
		{Pos{X: 9, Y: 1}, "东北方"},
		{Pos{X: 1, Y: 9}, "西南方"},
	}
	for _, tc := range cases {
		if got := directionName(from, tc.to); got != tc.want {
			t.Errorf("directionName(%+v) = %q, want %q", tc.to, got, tc.want)
		}
	}
}

func TestSealUnlocksStairsAndDescends(t *testing.T) {
	m := NewModel(7)
	m.startRun()
	m.modal = nil
	m.player = m.level.Stairs
	m.level.SealTaken = false

	m.interact()
	if m.depth != 1 {
		t.Fatal("descended without the floor seal")
	}

	m.level.SealTaken = true
	m.interact()
	if m.depth != 2 {
		t.Fatalf("depth = %d, want 2", m.depth)
	}
	if m.phase != PhasePlaying {
		t.Fatalf("phase = %v, want playing", m.phase)
	}
	if m.modal == nil || m.modal.Kind != ModalFloor {
		t.Fatal("expected a floor introduction after descending")
	}
}

func TestLorePageRequiresReading(t *testing.T) {
	m := NewModel(9)
	m.startRun()
	m.modal = nil
	m.level.StairsKnown = false
	oldSAN := m.san
	m.pickUp(&Item{Kind: ItemLore, Pos: m.player})

	if len(m.pages) != 1 {
		t.Fatalf("pages = %d, want 1", len(m.pages))
	}
	if m.level.StairsKnown {
		t.Fatal("picking up a page should not reveal the stairs automatically")
	}
	if m.modal != nil {
		t.Fatal("picking up a page should not open the lore modal")
	}
	if m.san != oldSAN {
		t.Fatal("picking up a page should not cost sanity")
	}

	m.Handle(ActionReadPage)
	if len(m.pages) != 0 {
		t.Fatalf("pages = %d, want 0 after reading", len(m.pages))
	}
	if !m.level.StairsKnown {
		t.Fatal("reading a page should reveal the stairs")
	}
	if m.modal == nil || m.modal.Kind != ModalLore {
		t.Fatal("reading a page should open the lore modal")
	}
	if m.san != oldSAN-6 {
		t.Fatalf("san = %d, want %d", m.san, oldSAN-6)
	}
}

func TestSealPickupDoesNotRevealStairs(t *testing.T) {
	m := NewModel(7)
	m.startRun()
	m.modal = nil
	m.level.StairsKnown = false

	m.pickUp(&Item{Kind: ItemSeal, Pos: m.player})

	if m.seals != 1 {
		t.Fatalf("seals = %d, want 1", m.seals)
	}
	if m.level.StairsKnown {
		t.Fatal("picking up the seal should not reveal the stairs")
	}
}

func TestStairsBecomeKnownWhenSeen(t *testing.T) {
	m := NewModel(23)
	m.startRun()
	m.modal = nil
	m.level.StairsKnown = false

	stairs := m.level.Stairs
	placed := false
	for _, d := range cardinal {
		p := Pos{X: stairs.X + d.X, Y: stairs.Y + d.Y}
		if m.level.walkable(p) {
			m.player = p
			placed = true
			break
		}
	}
	if !placed {
		t.Fatal("no walkable neighbor next to the stairs")
	}
	m.level.ComputeFOV(m.player, 6)

	if !m.level.StairsKnown {
		t.Fatal("seeing the stairs should mark them as known")
	}
}

func TestThreeFloorSealProgression(t *testing.T) {
	m := NewModel(31)
	m.startRun()
	m.modal = nil

	for floor := 1; floor <= TotalSeals; floor++ {
		sealPos, ok := m.level.sealPosition()
		if !ok {
			t.Fatalf("floor %d has no seal", floor)
		}
		seal := &Item{Kind: ItemSeal, Pos: sealPos}
		m.pickUp(seal)
		if m.seals != floor {
			t.Fatalf("floor %d: seals = %d", floor, m.seals)
		}
		m.player = m.level.Stairs
		m.interact()

		if floor < TotalSeals {
			if m.depth != floor+1 {
				t.Fatalf("after floor %d: depth = %d", floor, m.depth)
			}
			m.modal = nil
			continue
		}
		if m.modal == nil || m.modal.Kind != ModalGate {
			t.Fatal("three seals should open the gate choice")
		}
	}
}

func TestOilCapacity(t *testing.T) {
	m := NewModel(5)
	m.startRun()
	m.modal = nil

	m.oil = 90
	if !m.pickUp(&Item{Kind: ItemOil}) {
		t.Fatal("oil can should be consumed below the cap")
	}
	if m.oil != MaxOil {
		t.Fatalf("oil = %d, want %d", m.oil, MaxOil)
	}

	if m.pickUp(&Item{Kind: ItemOil}) {
		t.Fatal("oil can should not be consumed at the cap")
	}
	if m.oil != MaxOil {
		t.Fatalf("oil = %d, want %d", m.oil, MaxOil)
	}
}

func TestSugarInventoryAndUse(t *testing.T) {
	m := NewModel(41)
	m.startRun()
	m.modal = nil
	m.level.Items = []*Item{{Kind: ItemSugar, Pos: m.player}}
	m.san = MaxSAN

	m.checkPickups()
	if m.sugar != 1 || len(m.level.Items) != 0 {
		t.Fatal("sugar should be stored in the inventory when picked up")
	}
	if m.san != MaxSAN {
		t.Fatalf("picking up sugar changed sanity to %d", m.san)
	}

	m.Handle(ActionEatSugar)
	if m.sugar != 1 {
		t.Fatal("sugar should not be consumed at full sanity")
	}

	m.san = 90
	m.Handle(ActionEatSugar)
	if m.sugar != 0 {
		t.Fatalf("sugar = %d, want 0 after eating", m.sugar)
	}
	if m.san != MaxSAN {
		t.Fatalf("san = %d, want %d after eating sugar", m.san, MaxSAN)
	}
}

func TestSaltStunsNearbyEnemy(t *testing.T) {
	m := NewModel(11)
	m.startRun()
	m.modal = nil
	m.salt = 1

	var neighbor Pos
	found := false
	for _, d := range cardinal {
		p := Pos{X: m.player.X + d.X, Y: m.player.Y + d.Y}
		if m.level.walkable(p) {
			neighbor = p
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no walkable neighbor at the starting position")
	}
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: neighbor}
	m.level.Enemies = []*Enemy{enemy}
	m.useSalt()

	if m.salt != 0 {
		t.Fatalf("salt = %d, want 0", m.salt)
	}
	if enemy.Stun <= 0 {
		t.Fatal("nearby enemy was not stunned")
	}
	if m.wardTurns <= 0 {
		t.Fatal("salt ward was not activated")
	}
}

func TestSaltWardPreventsSqueezeDamage(t *testing.T) {
	m := NewModel(21)
	m.startRun()
	m.modal = nil
	m.level.Items = nil
	m.salt = 1

	var neighbor Pos
	var dx, dy int
	found := false
	for _, d := range cardinal {
		p := Pos{X: m.player.X + d.X, Y: m.player.Y + d.Y}
		if m.level.walkable(p) {
			neighbor = p
			dx, dy = d.X, d.Y
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no walkable neighbor at the starting position")
	}
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: neighbor}
	m.level.Enemies = []*Enemy{enemy}
	m.useSalt()
	oldHP := m.hp
	m.tryMove(dx, dy)

	if m.player != neighbor {
		t.Fatalf("player = %+v, want %+v", m.player, neighbor)
	}
	if m.hp != oldHP {
		t.Fatalf("salt ward did not prevent squeeze damage: hp = %d, want %d", m.hp, oldHP)
	}

	enemy.Stun = 0
	enemy.Cooldown = 0
	m.advanceTurn()
	if m.hp != oldHP {
		t.Fatalf("salt ward did not prevent an enemy attack: hp = %d, want %d", m.hp, oldHP)
	}
}

func TestEnemyAttackCreatesEscapeWindow(t *testing.T) {
	m := NewModel(51)
	m.startRun()
	m.modal = nil
	m.level.Items = nil

	var neighbor Pos
	for _, d := range cardinal {
		p := Pos{X: m.player.X + d.X, Y: m.player.Y + d.Y}
		if m.level.walkable(p) {
			neighbor = p
			break
		}
	}
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: neighbor}
	m.level.Enemies = []*Enemy{enemy}
	oldHP := m.hp
	m.advanceTurn()

	if m.hp >= oldHP {
		t.Fatal("enemy attack did not damage the player")
	}
	if enemy.Stun < 2 {
		t.Fatalf("enemy stun = %d, want at least 2", enemy.Stun)
	}
	if enemy.Alert {
		t.Fatal("enemy should lose alert after attacking")
	}
}

func TestEnemyLosesTrackWithoutSight(t *testing.T) {
	m := NewModel(52)
	m.startRun()
	m.modal = nil
	m.level.Items = nil

	var far Pos
	found := false
	for y := 0; y < m.level.Height && !found; y++ {
		for x := 0; x < m.level.Width; x++ {
			p := Pos{X: x, Y: y}
			if !m.level.walkable(p) || m.level.Visible[m.level.index(p)] {
				continue
			}
			if manhattan(p, m.player) >= 5 {
				far = p
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("no distant hidden cell found")
	}
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: far, Alert: true, LostSight: 2}
	m.level.Enemies = []*Enemy{enemy}
	m.advanceTurn()

	if enemy.Alert {
		t.Fatal("enemy should lose the player after three turns without sight")
	}
}

func TestSqueezePastEnemyCostsHealth(t *testing.T) {
	m := NewModel(12)
	m.startRun()
	m.modal = nil
	m.level.Items = nil

	var neighbor Pos
	var dx, dy int
	found := false
	for _, d := range cardinal {
		p := Pos{X: m.player.X + d.X, Y: m.player.Y + d.Y}
		if m.level.walkable(p) {
			neighbor = p
			dx, dy = d.X, d.Y
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no walkable neighbor at the starting position")
	}
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: neighbor}
	m.level.Enemies = []*Enemy{enemy}
	oldHP := m.hp
	oldPlayer := m.player
	m.tryMove(dx, dy)

	if m.player != neighbor {
		t.Fatalf("player = %+v, want %+v", m.player, neighbor)
	}
	if enemy.Pos != oldPlayer {
		t.Fatalf("enemy = %+v, want %+v", enemy.Pos, oldPlayer)
	}
	if m.hp != oldHP-SqueezeHPCost {
		t.Fatalf("hp = %d, want %d", m.hp, oldHP-SqueezeHPCost)
	}
}

func TestGateChoicesProduceEndings(t *testing.T) {
	m := NewModel(13)
	m.startRun()
	m.modal = nil
	m.depth = TotalSeals
	m.seals = TotalSeals
	m.player = m.level.Stairs

	m.interact()
	if m.modal == nil || m.modal.Kind != ModalGate {
		t.Fatal("expected the gate choice")
	}
	if len(m.modal.Options) != 2 {
		t.Fatalf("gate options = %d, want 2", len(m.modal.Options))
	}
	if m.modal.Selected != 0 {
		t.Fatalf("selected = %d, want the first option", m.modal.Selected)
	}

	m.Handle(ActionDown)
	if m.modal.Selected != 1 {
		t.Fatalf("selected = %d, want the second option", m.modal.Selected)
	}
	m.Handle(ActionDown)
	if m.modal.Selected != 1 {
		t.Fatalf("selected = %d, selection should stop at the last option", m.modal.Selected)
	}
	m.Handle(ActionUp)
	m.Handle(ActionUp)
	if m.modal.Selected != 0 {
		t.Fatalf("selected = %d, selection should stop at the first option", m.modal.Selected)
	}

	m.Handle(ActionConfirm)
	if m.phase != PhaseEnding || m.ending == nil || m.ending.Kind != EndingSeal {
		t.Fatal("gate choice 1 did not produce the seal ending")
	}

	m.startRun()
	m.modal = nil
	m.depth = TotalSeals
	m.seals = TotalSeals
	m.player = m.level.Stairs
	m.interact()
	m.Handle(ActionDown)
	m.Handle(ActionConfirm)
	if m.phase != PhaseEnding || m.ending == nil || m.ending.Kind != EndingEcho {
		t.Fatal("gate choice 2 at full sanity did not produce the echo ending")
	}
}

func TestSanityGateEndings(t *testing.T) {
	cases := []struct {
		name   string
		san    int
		listen bool
		want   EndingKind
	}{
		{"steady seal", 100, false, EndingSeal},
		{"shaken seal", 40, false, EndingCrackedDawn},
		{"broken seal", 20, false, EndingHollow},
		{"steady listen", 100, true, EndingEcho},
		{"shaken listen", 40, true, EndingEmbrace},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewModel(13)
			m.startRun()
			m.modal = nil
			m.depth = TotalSeals
			m.seals = TotalSeals
			m.player = m.level.Stairs
			m.san = tc.san
			m.interact()
			if m.modal == nil || m.modal.Kind != ModalGate {
				t.Fatal("expected the gate choice")
			}
			if tc.listen {
				m.Handle(ActionDown)
			}
			m.Handle(ActionConfirm)
			if m.phase != PhaseEnding || m.ending == nil || m.ending.Kind != tc.want {
				t.Fatalf("ending = %v, want %v", m.ending, tc.want)
			}
		})
	}
}

func TestMadnessAtTheGateEnding(t *testing.T) {
	gateModel := func(offset Pos, seals int) *Model {
		m := NewModel(13)
		m.startRun()
		m.modal = nil
		m.depth = TotalSeals
		m.seals = seals
		m.level = GenerateLevel(TotalSeals, m.rng)
		m.player = Pos{X: m.level.Stairs.X + offset.X, Y: m.level.Stairs.Y + offset.Y}
		m.san = 0
		return m
	}

	for _, offset := range []Pos{{}, {X: 4, Y: -4}, {X: -3, Y: 2}} {
		m := gateModel(offset, TotalSeals)
		m.checkEnd()
		if m.phase != PhaseEnding || m.ending == nil || m.ending.Kind != EndingThreshold {
			t.Fatalf("madness at offset %+v = %v, want the threshold ending", offset, m.ending)
		}
	}

	m := gateModel(Pos{X: 5, Y: 0}, TotalSeals)
	m.checkEnd()
	if m.ending == nil || m.ending.Kind != EndingMadness {
		t.Fatalf("madness outside the gate aura = %v, want the whisper ending", m.ending)
	}

	m = gateModel(Pos{X: 2, Y: 2}, TotalSeals-1)
	m.checkEnd()
	if m.ending == nil || m.ending.Kind != EndingMadness {
		t.Fatalf("madness without all seals = %v, want the whisper ending", m.ending)
	}

	m = NewModel(13)
	m.startRun()
	m.modal = nil
	m.san = 0
	m.checkEnd()
	if m.ending == nil || m.ending.Kind != EndingMadness {
		t.Fatalf("ordinary madness = %v, want the whisper ending", m.ending)
	}
}

func TestEndingShowsSeed(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 4242)
	app.model.startRun()
	app.model.modal = nil
	app.model.finish(EndingDeath)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "本局种子 4242") {
		t.Fatalf("ending screen is missing the run seed:\n%s", got)
	}
}

func TestAllEndingsHaveText(t *testing.T) {
	kinds := []EndingKind{
		EndingSeal, EndingEmbrace, EndingDeath, EndingMadness,
		EndingCrackedDawn, EndingHollow, EndingEcho, EndingThreshold,
	}
	for _, kind := range kinds {
		ending := buildEnding(kind)
		if ending == nil || ending.Title == "" || ending.English == "" || len(ending.Body) == 0 {
			t.Fatalf("ending %v is missing text", kind)
		}
	}
}

func TestGateCancelKeepsTheRunAlive(t *testing.T) {
	m := NewModel(13)
	m.startRun()
	m.modal = nil
	m.depth = TotalSeals
	m.seals = TotalSeals
	m.player = m.level.Stairs

	m.interact()
	m.Handle(ActionCancel)

	if m.modal != nil {
		t.Fatal("Esc should close the gate choice")
	}
	if m.phase != PhasePlaying || m.ending != nil {
		t.Fatal("Esc should not end the run")
	}
}

func TestSimulationRenderFlow(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 42)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "F H T A G N") {
		t.Fatalf("title screen missing title:\n%s", got)
	}

	app.model.Handle(ActionConfirm)
	app.model.Handle(ActionConfirm)
	app.model.Handle(ActionConfirm)
	app.Render()
	text := screenText(screen)
	if !strings.Contains(text, "调查员") || !strings.Contains(text, "低语记录") {
		t.Fatalf("game screen missing HUD:\n%s", text)
	}
	if !strings.Contains(text, "潮汐教堂") {
		t.Fatalf("game screen missing floor name:\n%s", text)
	}

	app.model.Handle(ActionHelp)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "FIELD NOTES") {
		t.Fatalf("help screen missing heading:\n%s", got)
	}

	app.model.modal = nil
	app.model.finish(EndingDeath)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "退 潮 之 后") {
		t.Fatalf("ending screen missing title:\n%s", got)
	}
}

func TestNarrowLayoutRenders(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(60, 20)

	app := NewApp(screen, 5)
	app.Render()
	for i := 0; i < 3; i++ {
		app.model.Handle(ActionConfirm)
	}
	app.Render()
	text := screenText(screen)
	if !strings.Contains(text, "生命") || !strings.Contains(text, "刻印") {
		t.Fatalf("compact HUD missing on narrow screen:\n%s", text)
	}
}

func TestVisibleStairsRenderAsMarker(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(46, 16)

	app := NewApp(screen, 8)
	app.model.startRun()
	app.model.modal = nil
	stairs := app.model.level.Stairs
	for _, d := range cardinal {
		p := Pos{X: stairs.X + d.X, Y: stairs.Y + d.Y}
		if app.model.level.walkable(p) {
			app.model.player = p
			break
		}
	}
	app.model.level.StairsKnown = false
	app.model.level.ComputeFOV(app.model.player, app.model.lightRadius())
	app.Render()
	if got := screenText(screen); !strings.Contains(got, ">") {
		t.Fatalf("visible stairs marker missing:\n%s", got)
	}
}

func TestMinimumSizeAndTooSmall(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(46, 16)

	app := NewApp(screen, 3)
	app.Render()
	app.model.Handle(ActionConfirm)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "不要让灯熄灭") {
		t.Fatalf("compact intro missing warning:\n%s", got)
	}
	app.model.Handle(ActionConfirm)
	app.model.Handle(ActionConfirm)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "生命") {
		t.Fatalf("minimum-size HUD missing:\n%s", got)
	}

	app.model.finish(EndingDeath)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "退 潮 之 后") {
		t.Fatalf("minimum-size ending missing:\n%s", got)
	}

	screen.SetSize(40, 10)
	app.Render()
	if got := screenText(screen); !strings.Contains(got, "终端太小") {
		t.Fatalf("small terminal warning missing:\n%s", got)
	}
}

func TestEscQuitsTitleAndConfirmsDuringPlay(t *testing.T) {
	m := NewModel(3)
	m.Handle(ActionCancel)
	if !m.quit {
		t.Fatal("Esc on the title screen should quit")
	}

	m = NewModel(3)
	m.Handle(ActionConfirm)
	m.Handle(ActionConfirm)
	m.modal = nil
	m.Handle(ActionCancel)
	if m.modal == nil || m.modal.Kind != ModalQuit {
		t.Fatal("Esc during play should open the quit confirmation")
	}
	if m.phase != PhasePlaying || m.quit {
		t.Fatal("Esc should only confirm the quit, not leave immediately")
	}

	m.Handle(ActionCancel)
	if m.modal != nil || m.quit {
		t.Fatal("Esc in the quit confirmation should keep the run alive")
	}
}

func TestWhisperLogReservesEightRows(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 42)
	for i := 0; i < 3; i++ {
		app.model.Handle(ActionConfirm)
	}
	app.model.modal = nil
	app.Render()

	lines := strings.Split(screenText(screen), "\n")
	if len(lines) < 30 {
		t.Fatalf("screen text rows = %d, want at least 30", len(lines))
	}
	divider := -1
	for i, line := range lines {
		if strings.Contains(line, "低语记录") {
			divider = i
			break
		}
	}
	if divider != 30-10 {
		t.Fatalf("whisper log divider row = %d, want %d", divider, 30-10)
	}
	if got := computeLayout(100, 30).logRows; got != 8 {
		t.Fatalf("whisper log rows = %d, want 8", got)
	}
}

func TestComputeLayoutTiers(t *testing.T) {
	wide := computeLayout(100, 30)
	if wide.tier != tierWide || wide.logRows != 8 || wide.sideW == 0 {
		t.Fatalf("wide layout = %+v", wide)
	}
	medium := computeLayout(100, 24)
	if medium.tier != tierMedium || medium.logRows != 6 {
		t.Fatalf("medium layout = %+v", medium)
	}
	compact := computeLayout(46, 16)
	if compact.tier != tierCompact || compact.logRows != 5 || compact.sideW != 0 {
		t.Fatalf("compact layout = %+v", compact)
	}
}

func TestEnemyDoesNotSeeThroughWall(t *testing.T) {
	m := NewModel(5)
	m.startRun()
	m.modal = nil

	l := newLevel(1)
	for _, x := range []int{2, 3, 4, 5, 7, 8} {
		l.carve(Pos{X: x, Y: 5})
	}
	m.level = l
	m.player = Pos{X: 5, Y: 5}
	m.level.ComputeFOV(m.player, m.lightRadius())
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: Pos{X: 7, Y: 5}, Alert: true, LostSight: 2}
	m.level.Enemies = []*Enemy{enemy}

	m.advanceTurn()
	if enemy.Alert {
		t.Fatal("enemy tracked the player through a wall")
	}
}

func TestCompactStatsFitMinimumWidth(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(46, 16)

	app := NewApp(screen, 8)
	for i := 0; i < 3; i++ {
		app.model.Handle(ActionConfirm)
	}
	app.model.modal = nil
	app.Render()

	if got := screenText(screen); !strings.Contains(got, "刻印 0/3") {
		t.Fatalf("compact stats are truncated at minimum width:\n%s", got)
	}
}

func TestSidebarHiddenWhenMapIsShort(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 20)

	app := NewApp(screen, 42)
	for i := 0; i < 3; i++ {
		app.model.Handle(ActionConfirm)
	}
	app.model.modal = nil
	app.Render()

	text := screenText(screen)
	if strings.Contains(text, "调查员") {
		t.Fatalf("sidebar should fall back to compact stats on a short map:\n%s", text)
	}
	if !strings.Contains(text, "生命 100") {
		t.Fatalf("compact stats missing after sidebar fallback:\n%s", text)
	}
}

func TestHelpStaysInsideBoxOnShortScreens(t *testing.T) {
	for _, height := range []int{16, 20} {
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatalf("init simulation screen: %v", err)
		}
		screen.SetSize(100, height)

		app := NewApp(screen, 42)
		for i := 0; i < 3; i++ {
			app.model.Handle(ActionConfirm)
		}
		app.model.Handle(ActionHelp)
		app.Render()

		text := screenText(screen)
		lines := strings.Split(text, "\n")
		footer, bottom := -1, -1
		for i, line := range lines {
			if strings.Contains(line, "↑↓ 翻页") {
				footer = i
			}
			if strings.Contains(line, "╚") {
				bottom = i
			}
		}
		if footer < 0 || bottom < 0 {
			t.Fatalf("%d rows: help box or footer missing:\n%s", height, text)
		}
		if footer >= bottom {
			t.Fatalf("%d rows: help footer overlaps the bottom border (footer %d, border %d)", height, footer, bottom)
		}
		if !strings.Contains(lines[footer], "页") {
			t.Fatalf("%d rows: help footer is missing the page indicator:\n%s", height, lines[footer])
		}
		if strings.Contains(lines[bottom], "◆") || strings.Contains(lines[bottom], "页") {
			t.Fatalf("%d rows: help content overlaps the bottom border:\n%s", height, lines[bottom])
		}
		screen.Fini()
	}
}

func TestTitleMenuSelectsHelp(t *testing.T) {
	m := NewModel(3)
	m.Handle(ActionDown)
	m.Handle(ActionConfirm)
	if m.modal == nil || m.modal.Kind != ModalHelp {
		t.Fatal("title menu should open the manual on the second item")
	}
	m.Handle(ActionCancel)
	if m.modal != nil || m.phase != PhaseTitle {
		t.Fatal("closing the manual should return to the title")
	}
}

func TestHelpPagesOnShortScreen(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 20)

	app := NewApp(screen, 42)
	for i := 0; i < 3; i++ {
		app.model.Handle(ActionConfirm)
	}
	app.model.Handle(ActionHelp)
	app.Render()
	page1 := screenText(screen)

	app.model.Handle(ActionDown)
	app.Render()
	page2 := screenText(screen)
	if page1 == page2 {
		t.Fatal("help page did not advance on a short screen")
	}
	if !strings.Contains(page2, "2/") {
		t.Fatalf("help page indicator did not advance:\n%s", page2)
	}
}

func TestEndingScrollsOnSmallScreen(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(46, 16)

	app := NewApp(screen, 42)
	app.model.startRun()
	app.model.modal = nil
	app.model.finish(EndingDeath)
	app.Render()
	before := screenText(screen)

	for i := 0; i < 4; i++ {
		app.model.Handle(ActionDown)
	}
	app.Render()
	after := screenText(screen)
	if before == after {
		t.Fatal("ending screen did not scroll on a small terminal")
	}
}

func TestLampToggleAndDarkness(t *testing.T) {
	m := NewModel(7)
	m.startRun()
	m.modal = nil
	m.level.Enemies = nil

	if !m.lampOn || m.lightRadius() != 6 {
		t.Fatal("lamp should start lit with a wide radius")
	}
	oil := m.oil
	m.Handle(ActionToggleLamp)
	if m.lampOn || m.lightRadius() != 2 {
		t.Fatal("turning the lamp off should shrink the light radius")
	}
	if m.oil != oil {
		t.Fatalf("turning the lamp off consumed oil: %d -> %d", oil, m.oil)
	}
	m.Handle(ActionToggleLamp)
	if !m.lampOn || m.lightRadius() != 6 {
		t.Fatal("turning the lamp back on should restore the radius")
	}
	if m.oil != oil-1 {
		t.Fatalf("lit turn should consume one oil: %d -> %d", oil, m.oil)
	}

	m.oil = 0
	m.lampOn = false
	m.Handle(ActionToggleLamp)
	if m.lampOn {
		t.Fatal("lamp should not light without oil")
	}
}

func TestDoorAndWaterNoise(t *testing.T) {
	m := NewModel(1)
	m.startRun()
	m.modal = nil
	l := newLevel(1)
	for x := 2; x <= 10; x++ {
		l.carve(Pos{X: x, Y: 5})
	}
	l.Start = Pos{X: 2, Y: 5}
	l.Stairs = Pos{X: 10, Y: 5}
	l.Tiles[l.index(Pos{X: 6, Y: 5})] = TileDoorClosed
	l.Tiles[l.index(Pos{X: 8, Y: 5})] = TileWater
	m.level = l
	m.player = Pos{X: 5, Y: 5}
	m.level.Enemies = nil
	m.level.ComputeFOV(m.player, m.lightRadius())

	m.tryMove(1, 0)
	if l.tile(Pos{X: 6, Y: 5}) != TileDoorOpen {
		t.Fatal("moving into a closed door should open it")
	}
	if m.player != (Pos{X: 5, Y: 5}) || m.noise != 4 {
		t.Fatalf("door opening: player=%+v noise=%d", m.player, m.noise)
	}
	m.tryMove(1, 0)
	if m.player != (Pos{X: 6, Y: 5}) || m.noise != 2 {
		t.Fatalf("normal move: player=%+v noise=%d", m.player, m.noise)
	}
	m.tryMove(1, 0)
	m.tryMove(1, 0)
	if m.player != (Pos{X: 8, Y: 5}) || m.noise != 5 {
		t.Fatalf("water move: player=%+v noise=%d", m.player, m.noise)
	}
}

func TestNoiseAlertsEnemyBehindWall(t *testing.T) {
	m := NewModel(5)
	m.startRun()
	m.modal = nil
	l := newLevel(1)
	for _, x := range []int{2, 3, 4, 5, 7, 8} {
		l.carve(Pos{X: x, Y: 5})
	}
	m.level = l
	m.player = Pos{X: 5, Y: 5}
	m.level.ComputeFOV(m.player, m.lightRadius())
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: Pos{X: 7, Y: 5}}
	m.level.Enemies = []*Enemy{enemy}

	m.noise = 5
	m.advanceTurn()
	if !enemy.Alert {
		t.Fatal("a loud action should alert a nearby enemy even through a wall")
	}

	enemy.Alert = false
	enemy.LostSight = 0
	m.noise = 0
	for i := 0; i < 3; i++ {
		m.advanceTurn()
	}
	if enemy.Alert {
		t.Fatal("silence should let the enemy lose track again")
	}
}

func TestAltarTradeMaxHPForOil(t *testing.T) {
	m := NewModel(3)
	m.startRun()
	m.modal = nil
	m.level.Enemies = nil
	if m.level.Altar == (Pos{}) {
		t.Fatal("generated level has no altar")
	}
	m.player = m.level.Altar
	m.hp = 100
	m.maxHP = 100
	m.oil = 20
	m.lampOn = false

	m.interact()
	if m.modal == nil || m.modal.Kind != ModalAltar {
		t.Fatal("standing on the altar should open the trade menu")
	}
	m.Handle(ActionConfirm)
	if m.maxHP != 90 || m.hp != 90 || m.oil != 60 {
		t.Fatalf("altar trade: hp=%d maxHP=%d oil=%d", m.hp, m.maxHP, m.oil)
	}

	m.maxHP = 30
	m.oil = 10
	m.hp = 30
	m.interact()
	m.Handle(ActionConfirm)
	if m.maxHP != 30 || m.oil != 10 {
		t.Fatalf("altar should refuse to take the last 30 max HP: maxHP=%d oil=%d", m.maxHP, m.oil)
	}
}

func corridorModel(seed int64) *Model {
	m := NewModel(seed)
	m.startRun()
	m.modal = nil
	l := newLevel(1)
	for x := 2; x <= 12; x++ {
		l.carve(Pos{X: x, Y: 5})
	}
	l.Start = Pos{X: 2, Y: 5}
	l.Stairs = Pos{X: 12, Y: 5}
	m.level = l
	m.player = l.Start
	m.level.ComputeFOV(m.player, m.lightRadius())
	return m
}

func TestDeepOneChasesThreeStepsThenRests(t *testing.T) {
	m := corridorModel(31)
	enemy := &Enemy{Kind: EnemyDeepOne, Pos: Pos{X: 8, Y: 5}, Alert: true}
	m.level.Enemies = []*Enemy{enemy}

	want := []int{7, 6, 5, 5}
	for i, wantX := range want {
		m.advanceTurn()
		if enemy.Pos.X != wantX {
			t.Fatalf("turn %d: enemy x = %d, want %d", i+1, enemy.Pos.X, wantX)
		}
	}
}

func TestWhispererKeepsItsSlowRhythm(t *testing.T) {
	m := corridorModel(31)
	enemy := &Enemy{Kind: EnemyWhisperer, Pos: Pos{X: 8, Y: 5}, Alert: true}
	m.level.Enemies = []*Enemy{enemy}

	want := []int{7, 7, 6, 6}
	for i, wantX := range want {
		m.advanceTurn()
		if enemy.Pos.X != wantX {
			t.Fatalf("turn %d: enemy x = %d, want %d", i+1, enemy.Pos.X, wantX)
		}
	}
}

func TestSealIsNotShownThroughFog(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(60, 20)

	app := NewApp(screen, 8)
	app.model.startRun()
	app.model.modal = nil
	level := app.model.level
	sealPos, ok := level.sealPosition()
	if !ok {
		t.Fatal("the level has no seal")
	}

	farthest := Pos{}
	farthestDist := -1
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			p := Pos{X: x, Y: y}
			if !level.walkable(p) {
				continue
			}
			if d := manhattan(p, sealPos); d > farthestDist {
				farthest, farthestDist = p, d
			}
		}
	}
	app.model.player = farthest
	for i := range level.Seen {
		level.Seen[i] = false
	}
	level.ComputeFOV(farthest, app.model.lightRadius())
	if level.Visible[level.index(sealPos)] {
		t.Skip("the seal is in sight from the farthest reachable cell")
	}

	app.Render()
	if got := screenRectText(screen, 0, 1, 60, 15); strings.Contains(got, "◈") {
		t.Fatalf("the seal should not be drawn through the fog:\n%s", got)
	}

	beside := Pos{}
	found := false
	for _, d := range cardinal {
		p := Pos{X: sealPos.X + d.X, Y: sealPos.Y + d.Y}
		if level.walkable(p) {
			beside = p
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no walkable cell next to the seal")
	}
	app.model.player = beside
	level.ComputeFOV(beside, app.model.lightRadius())
	app.Render()
	if got := screenRectText(screen, 0, 1, 60, 15); !strings.Contains(got, "◈") {
		t.Fatalf("the seal should be drawn once it is in sight:\n%s", got)
	}
}

func screenRectText(screen tcell.Screen, x, y, w, h int) string {
	var builder strings.Builder
	for row := y; row < y+h; row++ {
		for col := x; col < x+w; {
			text, _, width := screen.Get(col, row)
			if width < 1 {
				width = 1
			}
			builder.WriteString(text)
			col += width
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func screenText(screen tcell.Screen) string {
	w, h := screen.Size()
	var builder strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; {
			text, _, width := screen.Get(x, y)
			if width < 1 {
				width = 1
			}
			builder.WriteString(text)
			x += width
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func TestYNAreOnlyModalShortcuts(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 7)
	n := tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)
	y := tcell.NewEventKey(tcell.KeyRune, 'y', tcell.ModNone)
	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)

	app.HandleKey(n)
	if app.Model().quit {
		t.Fatal("n on the title screen should not quit")
	}

	for i := 0; i < 3; i++ {
		app.HandleKey(enter)
	}
	if app.Model().Phase() != PhasePlaying {
		t.Fatalf("phase = %v, want playing", app.Model().Phase())
	}
	oldTurn := app.Model().turn
	app.HandleKey(y)
	if app.Model().turn != oldTurn || app.Model().modal != nil {
		t.Fatal("y without a modal should not interact")
	}
	app.HandleKey(n)
	if app.Model().modal != nil {
		t.Fatal("n without a modal should not open the pause menu")
	}

	app.HandleKey(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone))
	if app.Model().modal == nil || app.Model().modal.Kind != ModalQuit {
		t.Fatal("esc should open the pause menu")
	}
	app.HandleKey(n)
	if app.Model().modal != nil {
		t.Fatal("n inside a modal should cancel it")
	}
}

func TestPageKeysOnlyScrollInMenus(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 7)
	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	for i := 0; i < 3; i++ {
		app.HandleKey(enter)
	}

	oldPlayer := app.Model().player
	oldTurn := app.Model().turn
	app.HandleKey(tcell.NewEventKey(tcell.KeyPgUp, 0, tcell.ModNone))
	if app.Model().player != oldPlayer || app.Model().turn != oldTurn {
		t.Fatal("page up during play should not move or spend a turn")
	}

	app.HandleKey(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	if app.Model().helpPage != 0 {
		t.Fatalf("help page = %d, want 0", app.Model().helpPage)
	}
	app.HandleKey(tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone))
	if app.Model().helpPage != 1 {
		t.Fatalf("help page = %d, want 1 after page down", app.Model().helpPage)
	}
}

func TestDrawingDoesNotMutateViewState(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 42)
	app.model.menuIndex = 99
	app.draw()
	if app.model.menuIndex != 99 {
		t.Fatal("drawing the title should not clamp menuIndex")
	}

	app.model.phase = PhaseIntro
	app.model.introScroll = 999
	app.draw()
	if app.model.introScroll != 999 {
		t.Fatal("drawing the intro should not clamp introScroll")
	}

	app.model.phase = PhaseEnding
	app.model.ending = buildEnding(EndingDeath)
	app.model.endScroll = 999
	app.draw()
	if app.model.endScroll != 999 {
		t.Fatal("drawing the ending should not clamp endScroll")
	}

	app.model.modal = &Modal{Kind: ModalHelp, Title: "调查手册"}
	app.model.helpPage = 99
	app.draw()
	if app.model.helpPage != 99 {
		t.Fatal("drawing help should not clamp helpPage")
	}
}

func TestNormalizeViewClampsViewState(t *testing.T) {
	m := NewModel(42)
	m.menuIndex = 99
	m.NormalizeView(100, 30)
	if m.menuIndex < 0 || m.menuIndex > 3 {
		t.Fatalf("menuIndex = %d, want 0..3", m.menuIndex)
	}

	m.phase = PhaseIntro
	m.introScroll = 999
	m.NormalizeView(100, 30)
	if m.introScroll < 0 || m.introScroll > 999 {
		t.Fatalf("introScroll = %d", m.introScroll)
	}
	if m.introScroll == 999 {
		t.Fatal("NormalizeView should clamp introScroll")
	}

	m.phase = PhaseEnding
	m.ending = buildEnding(EndingDeath)
	m.endScroll = 999
	m.NormalizeView(100, 30)
	if m.endScroll == 999 {
		t.Fatal("NormalizeView should clamp endScroll")
	}
	if m.endScroll < 0 {
		t.Fatalf("endScroll = %d", m.endScroll)
	}

	m.phase = PhasePlaying
	m.modal = &Modal{Kind: ModalHelp, Title: "调查手册"}
	m.helpPage = 99
	m.NormalizeView(100, 30)
	if m.helpPage == 99 {
		t.Fatal("NormalizeView should clamp helpPage")
	}
	if m.helpPage < 0 {
		t.Fatalf("helpPage = %d", m.helpPage)
	}
}
