package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"

	"github.com/defaultuser233/abyss-echo/internal/game"
)

var version = "dev"

func main() {
	var seed int64
	var showVersion bool
	var snapshot string
	var selfTest bool
	var savePath string
	var noSave bool
	flag.Int64Var(&seed, "seed", 0, "固定随机种子，便于复现同一局调查")
	flag.BoolVar(&showVersion, "version", false, "显示版本号")
	flag.StringVar(&savePath, "save", "", "存档路径（默认使用系统配置目录）")
	flag.BoolVar(&noSave, "no-save", false, "禁用存档与读档")
	flag.StringVar(&snapshot, "snapshot", "", "渲染指定尺寸 (如 100x30) 的界面快照并退出")
	flag.BoolVar(&selfTest, "self-test", false, "运行无头 TUI 自检并退出")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "FHTAGN — 克苏鲁式终端生存调查\n\n用法: %s [选项]\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if showVersion {
		fmt.Printf("FHTAGN %s\n", version)
		return
	}
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	if snapshot != "" {
		if err := runSnapshot(seed, snapshot); err != nil {
			fmt.Fprintf(os.Stderr, "快照失败: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if selfTest {
		if err := runSelfTest(seed); err != nil {
			fmt.Fprintf(os.Stderr, "自检失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("OK: FHTAGN %s 无头 TUI 自检通过 (seed=%d)\n", version, seed)
		return
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "无法初始化终端: %v\n", err)
		os.Exit(1)
	}
	app := game.NewApp(screen, seed)
	if noSave {
		savePath = ""
	} else if savePath == "" {
		savePath = game.DefaultSavePath()
	}
	app.SetSavePath(savePath)
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "运行失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("灯灭了。")
}

func runSnapshot(seed int64, size string) error {
	var w, h int
	if _, err := fmt.Sscanf(size, "%dx%d", &w, &h); err != nil || w < 1 || h < 1 {
		return fmt.Errorf("invalid size %q, want e.g. 100x30", size)
	}
	sim, err := newSim(w, h)
	if err != nil {
		return err
	}
	defer sim.Fini()

	app := game.NewApp(sim, seed)
	press := func(ev *tcell.EventKey) {
		app.HandleKey(ev)
		app.Render()
	}
	app.Render()
	fmt.Printf("=== TITLE %dx%d ===\n%s\n", w, h, screenText(sim))

	enter := func() {
		press(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	}
	enter()
	fmt.Printf("=== INTRO %dx%d ===\n%s\n", w, h, screenText(sim))
	enter()
	enter()
	fmt.Printf("=== GAMEPLAY %dx%d ===\n%s\n", w, h, screenText(sim))

	press(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	fmt.Printf("=== HELP %dx%d ===\n%s\n", w, h, screenText(sim))
	return nil
}

func runSelfTest(seed int64) error {
	sim, err := newSim(100, 30)
	if err != nil {
		return err
	}
	defer sim.Fini()

	app := game.NewApp(sim, seed)
	press := func(ev *tcell.EventKey) {
		app.HandleKey(ev)
		app.Render()
	}
	enter := func() {
		press(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	}
	app.Render()
	enter()
	enter()
	enter()
	if app.Model().Phase() != game.PhasePlaying {
		return fmt.Errorf("unexpected phase after intro: %v", app.Model().Phase())
	}
	press(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	press(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	press(tcell.NewEventKey(tcell.KeyRune, '.', tcell.ModNone))

	text := screenText(sim)
	for _, want := range []string{"调查员", "低语记录", "FHTAGN"} {
		if !strings.Contains(text, want) {
			return fmt.Errorf("self-test screen missing %q", want)
		}
	}
	return nil
}

func newSim(w, h int) (tcell.SimulationScreen, error) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		return nil, err
	}
	sim.SetSize(w, h)
	return sim, nil
}

func screenText(sim tcell.SimulationScreen) string {
	cells, w, h := sim.GetContents()
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; {
			c := cells[y*w+x]
			if len(c.Runes) == 0 {
				b.WriteByte(' ')
				x++
				continue
			}
			r := c.Runes[0]
			b.WriteRune(r)
			width := uniseg.StringWidth(string(r))
			if width < 1 {
				width = 1
			}
			x += width
		}
		b.WriteByte('\n')
	}
	return b.String()
}
