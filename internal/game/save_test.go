package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")

	m := NewModel(19281117)
	m.startRun()
	m.modal = nil
	m.depth = 2
	m.level = GenerateLevel(2, m.rng)
	m.player = m.level.Start
	m.hp = 77
	m.maxHP = 90
	m.san = 55
	m.oil = 33
	m.lampOn = false
	m.turn = 42
	m.salt = 1
	m.sugar = 2
	m.seals = 2
	m.wardTurns = 3
	m.log("测试日志。", ToneMystic)

	if err := m.Save(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read save: %v", err)
	}
	if len(raw) < 2 || raw[0] != 0x1f || raw[1] != 0x8b {
		t.Fatal("save file is not gzip compressed")
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if loaded.seed != m.seed || loaded.depth != m.depth || loaded.turn != m.turn {
		t.Fatalf("seed/depth/turn mismatch: %+v", loaded)
	}
	if loaded.player != m.player || loaded.hp != 77 || loaded.maxHP != 90 || loaded.san != 55 ||
		loaded.oil != 33 || loaded.lampOn || loaded.salt != 1 || loaded.sugar != 2 || loaded.seals != 2 {
		t.Fatalf("player state mismatch: %+v", loaded)
	}
	if len(loaded.messages) != len(m.messages) {
		t.Fatalf("messages = %d, want %d", len(loaded.messages), len(m.messages))
	}
	if loaded.level == nil || len(loaded.level.Tiles) != len(m.level.Tiles) {
		t.Fatal("level was not restored")
	}
	if loaded.level.Altar != m.level.Altar {
		t.Fatalf("altar = %+v, want %+v", loaded.level.Altar, m.level.Altar)
	}
	visible := 0
	for _, v := range loaded.level.Visible {
		if v {
			visible++
		}
	}
	if visible == 0 {
		t.Fatal("FOV was not recomputed on load")
	}
}

func TestSavePathFallsBackWhenUnwritable(t *testing.T) {
	base := t.TempDir()
	blocked := filepath.Join(base, "blocked")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(base, "good")
	got := firstWritableSavePath([]string{blocked, good})
	want := filepath.Join(good, "save.json")
	if got != want {
		t.Fatalf("save path = %q, want %q", got, want)
	}
	if _, err := os.Stat(good); err != nil {
		t.Fatalf("fallback directory was not created: %v", err)
	}
}

func TestLoadRejectsCorruptSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("not a save"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for a corrupt save")
	}
	if _, err := Load(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("expected an error for a missing save")
	}
}

func TestTitleContinueRequest(t *testing.T) {
	m := NewModel(1)
	m.SaveAvailable = true
	m.Handle(ActionConfirm)
	if !m.ConsumeLoadRequest() {
		t.Fatal("the continue item should request a load")
	}
	if m.ConsumeLoadRequest() {
		t.Fatal("load request should be consumed once")
	}
}

func TestAppAutosaveAndContinue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer sim.Fini()
	sim.SetSize(100, 30)

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	app := NewApp(sim, 7)
	app.SetSavePath(path)
	app.HandleKey(enter)
	app.HandleKey(enter)
	if !HasSave(path) {
		t.Fatal("entering the dungeon should autosave")
	}

	app2 := NewApp(sim, 99)
	app2.SetSavePath(path)
	if !app2.Model().SaveAvailable {
		t.Fatal("title screen should offer the existing save")
	}
	app2.HandleKey(enter)
	if app2.Model().Phase() != PhasePlaying {
		t.Fatalf("continue did not restore play, phase = %v", app2.Model().Phase())
	}
}

func TestPauseSaveRequest(t *testing.T) {
	m := NewModel(1)
	m.SaveEnabled = true
	m.startRun()
	m.modal = nil
	m.Handle(ActionCancel)
	if m.modal == nil || m.modal.Kind != ModalQuit {
		t.Fatal("Esc should open the pause menu")
	}
	m.Handle(ActionDown)
	m.Handle(ActionConfirm)
	if !m.ConsumeSaveRequest() {
		t.Fatal("save choice should request a save")
	}
	if !m.ConsumeSaveThenTitle() {
		t.Fatal("save choice should request returning to the title after saving")
	}
	if m.phase != PhasePlaying {
		t.Fatalf("phase = %v, want playing until the save succeeds", m.phase)
	}
	m.returnToTitle()
	if m.phase != PhaseTitle {
		t.Fatalf("phase = %v, want title", m.phase)
	}
}
