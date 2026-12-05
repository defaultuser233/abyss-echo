package game

import (
	"unicode"

	"github.com/gdamore/tcell/v2"
)

type App struct {
	screen   tcell.Screen
	model    *Model
	savePath string
}

func NewApp(screen tcell.Screen, seed int64) *App {
	return &App{
		screen: screen,
		model:  NewModel(seed),
	}
}

func (a *App) Model() *Model {
	return a.model
}

func (a *App) SetSavePath(path string) {
	a.savePath = path
	a.model.SaveEnabled = path != ""
	a.model.SaveAvailable = HasSave(path)
}

func (a *App) Render() {
	a.draw()
}

func (a *App) HandleKey(ev *tcell.EventKey) {
	if ev.Key() == tcell.KeyCtrlC {
		a.model.quit = true
		return
	}
	action := actionForKey(ev)
	if action == ActionNone {
		return
	}
	oldPhase := a.model.phase
	oldDepth := a.model.depth
	a.model.Handle(action)

	if a.model.ConsumeLoadRequest() {
		a.loadSave()
		return
	}
	if a.model.ConsumeSaveRequest() {
		a.saveGame()
	}
	if a.model.ConsumeDeleteRequest() {
		_ = DeleteSave(a.savePath)
		a.model.SaveAvailable = false
	}
	a.afterAction(oldPhase, oldDepth)
}

func (a *App) afterAction(oldPhase Phase, oldDepth int) {
	if a.savePath == "" {
		a.model.SaveAvailable = false
		return
	}
	a.model.SaveAvailable = HasSave(a.savePath)
	if a.model.phase == PhaseEnding && oldPhase != PhaseEnding {
		_ = DeleteSave(a.savePath)
		a.model.SaveAvailable = false
		return
	}
	if a.model.phase == PhasePlaying && (oldPhase != PhasePlaying || a.model.depth != oldDepth) {
		a.saveGame()
	}
}

func (a *App) saveGame() {
	if a.savePath == "" {
		a.model.log("存档未启用。", ToneNormal)
		return
	}
	if err := a.model.Save(a.savePath); err != nil {
		a.model.log("存档失败："+err.Error()+"（可用 -save 指定路径）", ToneBad)
		return
	}
	a.model.SaveAvailable = true
	a.model.log("进度已写入存档。", ToneGood)
}

func (a *App) loadSave() {
	if a.savePath == "" {
		return
	}
	loaded, err := Load(a.savePath)
	if err != nil {
		a.model.log("读档失败："+err.Error(), ToneBad)
		a.model.SaveAvailable = HasSave(a.savePath)
		return
	}
	loaded.SaveAvailable = true
	loaded.SaveEnabled = a.savePath != ""
	a.model = loaded
}

func (a *App) Run() error {
	if err := a.screen.Init(); err != nil {
		return err
	}
	defer a.screen.Fini()

	a.screen.SetStyle(styleBase)
	a.screen.HideCursor()
	a.screen.Clear()
	a.draw()

	for !a.model.quit {
		event := a.screen.PollEvent()
		if event == nil {
			break
		}
		switch ev := event.(type) {
		case *tcell.EventKey:
			a.HandleKey(ev)
			if !a.model.quit {
				a.Render()
			}
		case *tcell.EventResize:
			a.screen.Sync()
			a.Render()
		case *tcell.EventError:
			return ev
		}
	}
	return nil
}

func actionForKey(event *tcell.EventKey) Action {
	switch event.Key() {
	case tcell.KeyUp, tcell.KeyPgUp:
		return ActionUp
	case tcell.KeyDown, tcell.KeyPgDn:
		return ActionDown
	case tcell.KeyLeft:
		return ActionLeft
	case tcell.KeyRight:
		return ActionRight
	case tcell.KeyEnter:
		return ActionConfirm
	case tcell.KeyEsc:
		return ActionCancel
	case tcell.KeyCtrlC:
		return ActionQuit
	}
	r := unicode.ToLower(event.Rune())
	switch r {
	case 'w':
		return ActionUp
	case 's':
		return ActionDown
	case 'a':
		return ActionLeft
	case 'd':
		return ActionRight
	case ' ', '.':
		return ActionWait
	case 'f':
		return ActionUseSalt
	case 'e':
		return ActionReadPage
	case 'c':
		return ActionEatSugar
	case 't':
		return ActionToggleLamp
	case '?', 'h':
		return ActionHelp
	case 'q':
		return ActionQuit
	case 'r':
		return ActionRestart
	case 'y':
		return ActionConfirm
	case 'n':
		return ActionCancel
	}
	return ActionNone
}
