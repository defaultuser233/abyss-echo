package game

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func rewriteSave(t *testing.T, path string, mutate func(*saveFile)) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if err := zr.Close(); err != nil {
		t.Fatal(err)
	}
	var sf saveFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		t.Fatal(err)
	}
	mutate(&sf)
	raw, err = json.Marshal(sf)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadClampsOutOfRangeState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")

	m := NewModel(77)
	m.startRun()
	m.modal = nil
	m.turn = 5
	m.maxHP = 90
	m.hp = 80
	m.san = 55
	m.oil = 33
	m.salt = 1
	m.sugar = 1
	m.seals = 1
	m.wardTurns = 2
	m.sanTier = 1
	m.pages = []int{1}
	m.log("存档测试。", ToneNormal)
	if err := m.Save(path); err != nil {
		t.Fatal(err)
	}

	rewriteSave(t, path, func(sf *saveFile) {
		sf.Turn = -10
		sf.MaxHP = 999
		sf.HP = 999
		sf.Sanity = 999
		sf.Oil = 999
		sf.Salt = 999
		sf.Sugar = 999
		sf.Seals = 999
		sf.WardTurns = 999
		sf.SanTier = 999
		sf.Pages = []int{1, 9, 2, 3, 3}
		sf.Messages = make([]Message, MaxMessages+5)
		for i := range sf.Messages {
			sf.Messages[i] = Message{Turn: i, Text: "x"}
		}
	})

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.turn != 0 {
		t.Fatalf("turn = %d, want 0", loaded.turn)
	}
	if loaded.maxHP != StartHP || loaded.hp != StartHP {
		t.Fatalf("hp = %d/%d, want %d/%d", loaded.hp, loaded.maxHP, StartHP, StartHP)
	}
	if loaded.san != MaxSAN {
		t.Fatalf("san = %d, want %d", loaded.san, MaxSAN)
	}
	if loaded.oil != MaxOil {
		t.Fatalf("oil = %d, want %d", loaded.oil, MaxOil)
	}
	if loaded.salt != MaxSalt {
		t.Fatalf("salt = %d, want %d", loaded.salt, MaxSalt)
	}
	if loaded.sugar != MaxSugar {
		t.Fatalf("sugar = %d, want %d", loaded.sugar, MaxSugar)
	}
	if loaded.seals != TotalSeals {
		t.Fatalf("seals = %d, want %d", loaded.seals, TotalSeals)
	}
	if loaded.wardTurns != WardTurns {
		t.Fatalf("wardTurns = %d, want %d", loaded.wardTurns, WardTurns)
	}
	if loaded.sanTier != 3 {
		t.Fatalf("sanTier = %d, want 3", loaded.sanTier)
	}
	if len(loaded.pages) != 3 {
		t.Fatalf("pages = %v, want three valid entries", loaded.pages)
	}
	if len(loaded.messages) != MaxMessages || loaded.messages[0].Turn != 5 {
		t.Fatalf("messages = %d, first turn = %d", len(loaded.messages), loaded.messages[0].Turn)
	}
	if loaded.level.Depth != loaded.depth {
		t.Fatalf("level depth = %d, model depth = %d", loaded.level.Depth, loaded.depth)
	}
}

func TestSaveCleansUpTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")

	m := NewModel(11)
	m.startRun()
	m.modal = nil
	for i := 0; i < 2; i++ {
		if err := m.Save(path); err != nil {
			t.Fatal(err)
		}
	}
	leftovers, err := filepath.Glob(filepath.Join(dir, ".fhtagn-save-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Fatalf("temporary saves left behind: %v", leftovers)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("the old fixed .tmp path should not be used")
	}
}

func hasLogMessage(m *Model, want string) bool {
	for _, message := range m.messages {
		if strings.Contains(message.Text, want) {
			return true
		}
	}
	return false
}

func TestSaveFailureKeepsRunInGame(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(blocker, "save.json")

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 7)
	app.SetSavePath(path)
	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	for i := 0; i < 3; i++ {
		app.HandleKey(enter)
	}
	if app.Model().Phase() != PhasePlaying {
		t.Fatalf("phase = %v, want playing", app.Model().Phase())
	}

	app.HandleKey(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone))
	app.HandleKey(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	app.HandleKey(enter)

	if app.Model().Phase() != PhasePlaying {
		t.Fatalf("phase = %v, want to stay in the game after a failed save", app.Model().Phase())
	}
	if app.Model().SaveAvailable {
		t.Fatal("a failed save should not advertise an available save")
	}
	if !hasLogMessage(app.Model(), "调查进度仍保留") {
		t.Fatal("manual save failure was not logged")
	}
}

func TestSaveThenTitleReturnsToTitle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)

	app := NewApp(screen, 7)
	app.SetSavePath(path)
	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	for i := 0; i < 3; i++ {
		app.HandleKey(enter)
	}
	app.HandleKey(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone))
	app.HandleKey(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	app.HandleKey(enter)

	if app.Model().Phase() != PhaseTitle {
		t.Fatalf("phase = %v, want title after a successful save", app.Model().Phase())
	}
	if !HasSave(path) {
		t.Fatal("save file was not written")
	}
	if !app.Model().SaveAvailable {
		t.Fatal("title should offer the saved investigation")
	}
}
