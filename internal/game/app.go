package game

import (
	"errors"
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
	if a.screen == nil {
		return
	}
	w, h := a.screen.Size()
	a.model.NormalizeView(w, h)
	a.draw()
}

func (a *App) HandleKey(ev *tcell.EventKey) {
	if ev.Key() == tcell.KeyCtrlC {
		a.model.quit = true
		return
	}
	action := a.actionForKey(ev)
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
		saveThenTitle := a.model.ConsumeSaveThenTitle()
		if err := a.saveGame(); err != nil {
			a.model.log("存档失败："+err.Error()+"。调查进度仍保留。", ToneBad)
		} else if saveThenTitle {
			a.model.returnToTitle()
		}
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
		if err := a.saveGame(); err != nil {
			a.model.log("自动存档失败："+err.Error(), ToneBad)
		}
	}
}

func (a *App) saveGame() error {
	if a.savePath == "" {
		return errors.New("存档未启用")
	}
	if err := a.model.Save(a.savePath); err != nil {
		return err
	}
	a.model.SaveAvailable = true
	a.model.log("进度已写入存档。", ToneGood)
	return nil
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
	a.Render()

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

// actionForKey keeps context-sensitive shortcuts out of the global key map.
// Page keys only browse menus and scrollable views; Y/N only answer an open modal.
func (a *App) actionForKey(event *tcell.EventKey) Action {
	if a.model.modal != nil {
		switch unicode.ToLower(event.Rune()) {
		case 'y':
			return ActionConfirm
		case 'n':
			return ActionCancel
		}
	}
	switch event.Key() {
	case tcell.KeyPgUp:
		if a.model.phase == PhasePlaying && a.model.modal == nil {
			return ActionNone
		}
		return ActionUp
	case tcell.KeyPgDn:
		if a.model.phase == PhasePlaying && a.model.modal == nil {
			return ActionNone
		}
		return ActionDown
	}
	return actionForKey(event)
}

func actionForKey(event *tcell.EventKey) Action {
	switch event.Key() {
	case tcell.KeyUp:
		return ActionUp
	case tcell.KeyDown:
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
	}
	return ActionNone
}
