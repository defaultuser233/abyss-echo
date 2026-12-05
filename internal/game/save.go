package game

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

const (
	SaveVersion  = 1
	maxSaveBytes = 8 << 20
	maxLevelSide = 512
)

type saveFile struct {
	Version int `json:"version"`

	Seed  int64  `json:"seed"`
	Depth int    `json:"depth"`
	Level *Level `json:"level"`
	Turn  int    `json:"turn"`

	Player    Pos   `json:"player"`
	HP        int   `json:"hp"`
	MaxHP     int   `json:"max_hp"`
	Sanity    int   `json:"san"`
	Oil       int   `json:"oil"`
	LampOn    bool  `json:"lamp_on"`
	Salt      int   `json:"salt"`
	Sugar     int   `json:"sugar"`
	Seals     int   `json:"seals"`
	Pages     []int `json:"pages"`
	WardTurns int   `json:"ward_turns"`
	WardFresh bool  `json:"ward_fresh"`
	SanTier   int   `json:"san_tier"`
	OilWarned bool  `json:"oil_warned"`

	Messages []Message `json:"messages"`
	SavedAt  time.Time `json:"saved_at"`
}

func DefaultSavePath() string {
	var candidates []string
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		candidates = append(candidates, filepath.Join(dir, "fhtagn-echo"))
	}
	if dir, err := os.UserCacheDir(); err == nil && dir != "" {
		candidates = append(candidates, filepath.Join(dir, "fhtagn-echo"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".fhtagn-echo"))
	}
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		candidates = append(candidates, filepath.Join(cwd, ".fhtagn-echo"))
	}
	candidates = append(candidates, filepath.Join(os.TempDir(), "fhtagn-echo"))
	return firstWritableSavePath(candidates)
}

func firstWritableSavePath(candidates []string) string {
	for _, dir := range candidates {
		if writableDir(dir) {
			return filepath.Join(dir, "save.json")
		}
	}
	return "fhtagn-echo-save.json"
}

func writableDir(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func (m *Model) Save(path string) error {
	if path == "" {
		return errors.New("empty save path")
	}
	if m.level == nil || m.phase == PhaseEnding {
		return errors.New("no active investigation to save")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	sf := saveFile{
		Version:   SaveVersion,
		Seed:      m.seed,
		Depth:     m.depth,
		Level:     m.level,
		Turn:      m.turn,
		Player:    m.player,
		HP:        m.hp,
		MaxHP:     m.maxHP,
		Sanity:    m.san,
		Oil:       m.oil,
		LampOn:    m.lampOn,
		Salt:      m.salt,
		Sugar:     m.sugar,
		Seals:     m.seals,
		Pages:     m.pages,
		WardTurns: m.wardTurns,
		WardFresh: m.wardFresh,
		SanTier:   m.sanTier,
		OilWarned: m.oilWarned,
		Messages:  m.messages,
		SavedAt:   time.Now(),
	}
	raw, err := json.Marshal(sf)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return err
	}
	if _, err := zw.Write(raw); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".fhtagn-save-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(buf.Bytes()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func Load(path string) (*Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
		return nil, errors.New("存档损坏：不是有效的 gzip 数据")
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	raw, err := io.ReadAll(io.LimitReader(zr, maxSaveBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxSaveBytes {
		return nil, errors.New("存档解压后过大")
	}

	var sf saveFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		return nil, err
	}
	if sf.Version != SaveVersion {
		return nil, fmt.Errorf("存档版本不兼容：文件为 v%d，本程序为 v%d", sf.Version, SaveVersion)
	}
	if sf.Depth < 1 || sf.Depth > TotalSeals || sf.Level == nil {
		return nil, errors.New("存档缺少有效的楼层数据")
	}
	lv := sf.Level
	if lv.Width <= 0 || lv.Height <= 0 || lv.Width > maxLevelSide || lv.Height > maxLevelSide ||
		len(lv.Tiles) != lv.Width*lv.Height ||
		len(lv.Seen) != len(lv.Tiles) || len(lv.Visible) != len(lv.Tiles) {
		return nil, errors.New("存档中的地图尺寸非法")
	}
	if !lv.inBounds(sf.Player) || !lv.walkable(sf.Player) {
		return nil, errors.New("存档中的调查员坐标非法")
	}
	if !lv.walkable(lv.Start) || !lv.walkable(lv.Stairs) {
		return nil, errors.New("存档中的楼梯坐标非法")
	}
	for _, item := range lv.Items {
		if item == nil || !lv.inBounds(item.Pos) || !lv.walkable(item.Pos) {
			return nil, errors.New("存档中的物品坐标非法")
		}
	}
	for _, enemy := range lv.Enemies {
		if enemy == nil || !lv.inBounds(enemy.Pos) || !lv.walkable(enemy.Pos) {
			return nil, errors.New("存档中的敌人坐标非法")
		}
	}
	if lv.Altar != (Pos{}) && !lv.walkable(lv.Altar) {
		return nil, errors.New("存档中的祭坛坐标非法")
	}
	if sf.HP <= 0 || sf.Sanity <= 0 {
		return nil, errors.New("存档中的调查已经结束")
	}

	m := NewModel(sf.Seed)
	m.phase = PhasePlaying
	m.modal = nil
	m.ending = nil
	m.depth = sf.Depth
	m.level = lv
	lv.Depth = sf.Depth
	m.player = sf.Player
	m.turn = maxInt(0, sf.Turn)
	m.maxHP = clampInt(sf.MaxHP, MinMaxHP, StartHP)
	m.hp = clampInt(sf.HP, 1, m.maxHP)
	m.san = clampInt(sf.Sanity, 1, MaxSAN)
	m.oil = clampInt(sf.Oil, 0, MaxOil)
	m.lampOn = sf.LampOn && m.oil > 0
	m.salt = clampInt(sf.Salt, 0, MaxSalt)
	m.sugar = clampInt(sf.Sugar, 0, MaxSugar)
	m.seals = clampInt(sf.Seals, 0, TotalSeals)
	m.pages = validSavePages(sf.Pages)
	m.wardTurns = clampInt(sf.WardTurns, 0, WardTurns)
	m.wardFresh = sf.WardFresh && m.wardTurns > 0
	m.sanTier = clampInt(sf.SanTier, 0, 3)
	m.oilWarned = sf.OilWarned
	m.messages = append([]Message(nil), sf.Messages...)
	if len(m.messages) > MaxMessages {
		m.messages = m.messages[len(m.messages)-MaxMessages:]
	}
	m.saveThenTitle = false
	m.noise = 0
	m.flash = 0
	m.rng = rand.New(rand.NewSource(sf.Seed ^ int64(m.turn*7919+13)))
	m.level.ComputeFOV(m.player, m.lightRadius())
	return m, nil
}

func validSavePages(pages []int) []int {
	valid := make([]int, 0, minInt(len(pages), TotalSeals))
	for _, depth := range pages {
		if depth < 1 || depth > TotalSeals {
			continue
		}
		if len(valid) >= TotalSeals {
			break
		}
		valid = append(valid, depth)
	}
	return valid
}

func HasSave(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Size() > 0
}

func DeleteSave(path string) error {
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
