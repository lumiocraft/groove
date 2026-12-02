//go:build windows

// Package overlay draws the toy on the Windows desktop and feeds it the
// loudness of whatever audio is playing.
package overlay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/lumiocraft/groove/internal/audio"
	"github.com/lumiocraft/groove/internal/groove"
	"github.com/lumiocraft/groove/internal/migrate"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessage         = user32.NewProc("PostMessageW")
	pSetTimer            = user32.NewProc("SetTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pGetClassName        = user32.NewProc("GetClassNameW")
	pIsIconic            = user32.NewProc("IsIconic")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmNcHitTest   = 0x0084
	wmNcLDblClk   = 0x00A3
	wmNcRButtonUp = 0x00A5
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmRButtonUp   = 0x0205
	wmApp         = 0x8000
	htCaption     = 2

	wsPopup        = 0x80000000
	wsExLayered    = 0x00080000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	ulwAlpha       = 2
	acSrcOver      = 0
	acSrcAlpha     = 1
	swShow         = 5
	swpNoSize      = 0x1
	swpNoMove      = 0x2
	swpNoZOrder    = 0x4
	swpNoActivate  = 0x10
	spiGetWorkArea = 0x30
	mfString       = 0
	mfChecked      = 8
	mfGrayed       = 1
	mfSeparator    = 0x800
	mfPopup        = 0x10
	tpmRightButton = 0x2
	tpmReturnCmd   = 0x100
	nimAdd         = 0
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idRecord   = 5
	idCounter  = 6
	idReact    = 7
	idLookBase = 20
	idPalBase  = 40
	idBgBase   = 60
	idSizeBase = 80

	trayMsg     = wmApp + 1
	timerID     = 1
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "Groove"
	oldRunValue = "LumioGroove"
	repoURL     = "https://github.com/lumiocraft/groove"
)

var hwndTopmost = ^uintptr(0)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

// Options are the command-line overrides.

// Options are the command-line overrides.
type Options struct {
	Look, Palette, Bg, Caption string
	Record                     bool
}

// Config lives in %AppData%\Groove\config.json.
type Config struct {
	Look    string `json:"look,omitempty"`
	Palette string `json:"palette,omitempty"`
	Bg      string `json:"bg,omitempty"`
	Size    int    `json:"size,omitempty"` // window width in pixels
	Counter bool   `json:"counter"`
	React   bool   `json:"react"`
	Record  bool   `json:"record,omitempty"`
	X       int    `json:"x,omitempty"`
	Y       int    `json:"y,omitempty"`
}

var sizes = []struct {
	Name string
	W    int
}{{"Small", 180}, {"Medium", 270}, {"Large", 360}, {"XL (540 wide)", 540}}

var bgNames = []struct{ Key, Name string }{
	{"dark", "Dark"}, {"green", "Green screen"}, {"transparent", "Transparent"}, {"light", "Light"},
}

type app struct {
	version string
	hwnd    uintptr
	cfg     Config
	caption string
	model   *groove.Model
	an      *groove.Analyzer
	cap     *audio.Loopback
	demo    bool
	canvas  *groove.Canvas
	w, h    int
	memDC   uintptr
	dib     uintptr
	oldBmp  uintptr
	bits    []byte
	prev    []byte
	last    time.Time
	paused  bool
	icon    uintptr
	taskbar uint32
	lastTop time.Time
	frames  int
	clock   float64
	prevBt  int
}

var theApp *app

func cfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Groove", "config.json")
}

// oldCfgPath is where versions before the rename kept the settings.
func oldCfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Lumio", "Groove", "config.json")
}

func (a *app) loadConfig() {
	migrateAutorun()
	_, _ = migrate.CopyOnce(oldCfgPath(), cfgPath())
	a.cfg = Config{Look: "aura", Palette: "ember", Bg: "transparent", Size: 270, React: true}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	if a.cfg.Size < 120 || a.cfg.Size > 1080 {
		a.cfg.Size = 270
	}
}

func (a *app) saveConfig() {
	p := cfgPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func (a *app) lookIdx() int {
	for i, k := range groove.LookKeys {
		if k == a.cfg.Look {
			return i
		}
	}
	return 0
}

func (a *app) palIdx() int {
	for i, p := range groove.Palettes {
		if p.Key == a.cfg.Palette {
			return i
		}
	}
	return 0
}

func (a *app) bgMode() groove.Background {
	switch a.cfg.Bg {
	case "dark":
		return groove.BgDark
	case "green":
		return groove.BgGreen
	case "light":
		return groove.BgLight
	}
	return groove.BgNone
}

func (a *app) style() groove.Style {
	return groove.Style{
		Look: groove.Look(a.lookIdx()), Palette: a.palIdx(), Bg: a.bgMode(),
		Counter: a.cfg.Counter, Caption: a.caption, Reaction: a.cfg.React,
	}
}

// Run starts the toy and blocks until the user quits.
func Run(version string, opts Options) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pSetProcessDPIAware.Call()
	name := u16(`Local\GrooveSingleton`)
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return fmt.Errorf("mutex: %w", err)
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		return nil
	}

	a := &app{version: version, last: time.Now()}
	theApp = a
	a.loadConfig()
	if opts.Look != "" {
		a.cfg.Look = opts.Look
	}
	if opts.Palette != "" {
		a.cfg.Palette = opts.Palette
	}
	if opts.Bg != "" {
		a.cfg.Bg = opts.Bg
	}
	if opts.Record {
		a.cfg.Record = true
	}
	a.caption = opts.Caption
	a.applyRecordDefaults(opts)
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()

	if !a.cfg.Record {
		a.addTray()
	}
	pSetTimer.Call(a.hwnd, timerID, 16, 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// applyRecordDefaults gives record mode its clean look unless the user chose
// a background on the command line.
func (a *app) applyRecordDefaults(opts Options) {
	if a.cfg.Record {
		a.cfg.Counter = true
		if opts.Bg == "" && a.cfg.Bg == "transparent" {
			a.cfg.Bg = "dark"
		}
	}
}

// SelfTest builds the window and runs a few hundred frames on the demo track.
func SelfTest() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()

	a := &app{version: "selftest", last: time.Now(), demo: true}
	theApp = a
	a.loadConfig()
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()
	a.demo = true
	for i := 0; i < 200; i++ {
		a.step(1.0 / 60)
	}
	if a.frames < 100 {
		return fmt.Errorf("only %d frames drawn", a.frames)
	}
	if err := writeSnapshot(a); err != nil {
		return err
	}
	return nil
}

func (a *app) init() error {
	a.model = groove.NewModel(time.Now().UnixNano())
	a.an = groove.NewAnalyzer()
	a.resizeCanvas()

	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("GrooveWindow")
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		Cursor:    cur,
		ClassName: cls,
	}
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	x, y := a.cfg.X, a.cfg.Y
	if x == 0 && y == 0 {
		wa := a.workArea()
		x = int(wa.X+wa.W) - a.w - 40
		y = int(wa.Y+wa.H) - a.h - 40
		if y < 0 {
			y = 0
		}
	}
	hwnd, _, e := pCreateWindowEx.Call(
		wsExLayered|wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Groove"))), wsPopup,
		uintptr(x), uintptr(y), uintptr(a.w), uintptr(a.h), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", e)
	}
	a.hwnd = hwnd
	a.taskbar = uint32(a.regMsg("TaskbarCreated"))
	a.makeSurface()
	a.startAudio()
	a.draw()
	pShowWindow.Call(hwnd, swShow)
	return nil
}

func (a *app) startAudio() {
	if a.demo {
		return
	}
	a.cap = audio.Start(func(mono []float32, sr float64) { a.an.Push(mono, sr) })
	select {
	case <-a.cap.Started:
	case <-time.After(3 * time.Second):
	}
	if a.cap.Err != nil {
		a.demo = true
	}
}

func (a *app) shutdown() {
	a.saveConfig()
	a.delTray()
	if a.cap != nil {
		a.cap.Stop()
	}
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
	}
	if a.hwnd != 0 {
		pDestroyWindow.Call(a.hwnd)
		a.hwnd = 0
	}
}

func (a *app) regMsg(s string) uintptr {
	r, _, _ := pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(u16(s))))
	return r
}

// resizeCanvas sets the window size: 9:16 portrait in record mode, a slightly
// squarer 9:11 widget otherwise.
func (a *app) resizeCanvas() {
	a.w = a.cfg.Size
	if a.cfg.Record {
		a.h = a.w * 16 / 9
	} else {
		a.h = a.w * 11 / 9
	}
	a.canvas = groove.NewCanvas(a.w, a.h, 2)
}

func (a *app) makeSurface() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
	}
	screen, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(a.w), Height: -int32(a.h), Planes: 1, BitCount: 32}
	var p unsafe.Pointer
	a.dib, _, _ = pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&p)), 0, 0)
	pReleaseDC.Call(0, screen)
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.dib)
	n := a.w * a.h * 4
	a.bits = unsafe.Slice((*byte)(p), n)
	a.prev = make([]byte, n)
}

type workRect struct{ X, Y, W, H float64 }

func (a *app) workArea() workRect {
	var wa rect
	pSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if wa.Right-wa.Left < 200 || wa.Bottom-wa.Top < 200 {
		return workRect{0, 0, 1280, 720}
	}
	return workRect{float64(wa.Left), float64(wa.Top), float64(wa.Right - wa.Left), float64(wa.Bottom - wa.Top)}
}

func (a *app) windowPos() (int, int) {
	var r rect
	pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
	return int(r.Left), int(r.Top)
}

// step advances the model by dt using live audio, or the demo track when no
// audio device could be opened.
func (a *app) step(dt float64) {
	var f groove.Frame
	if a.demo {
		a.clock += dt
		f = groove.Synth(a.clock)
		bi := int(a.clock / (60.0 / 124))
		if bi != a.prevBt {
			f.Beat = true
			a.prevBt = bi
		}
	} else {
		f = a.an.Frame(dt)
	}
	a.model.Update(dt, f)
	a.draw()
	a.frames++
}

func (a *app) tick() {
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	if a.paused {
		return
	}
	a.step(dt)
	if now.Sub(a.lastTop) > 3*time.Second {
		a.lastTop = now
		pSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate)
	}
}

func (a *app) draw() {
	a.canvas.Clear()
	groove.Draw(a.canvas, a.style(), a.model.Pose())
	img := a.canvas.Downsample()
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		al := uint32(px[i+3])
		if al == 0 {
			a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = 0, 0, 0, 0
			continue
		}
		a.bits[i] = byte(uint32(px[i+2]) * al / 255)
		a.bits[i+1] = byte(uint32(px[i+1]) * al / 255)
		a.bits[i+2] = byte(uint32(px[i]) * al / 255)
		a.bits[i+3] = px[i+3]
	}
	if bytes.Equal(a.bits, a.prev) {
		return
	}
	copy(a.prev, a.bits)
	screen, _, _ := pGetDC.Call(0)
	sz := size{int32(a.w), int32(a.h)}
	src := point{}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	pUpdateLayeredWindow.Call(a.hwnd, screen, 0, uintptr(unsafe.Pointer(&sz)), a.memDC,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	pReleaseDC.Call(0, screen)
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmNcHitTest:
			// The whole window is a title bar, so it drags anywhere.
			return htCaption
		case wmNcLDblClk:
			a.model.Boop()
			return 0
		case wmNcRButtonUp, wmRButtonUp:
			a.showMenu()
			return 0
		case wmCommand:
			a.command(int(wParam & 0xffff))
			return 0
		case trayMsg:
			if uint32(lParam&0xffff) == wmRButtonUp {
				a.showMenu()
			}
			return 0
		case wmClose, wmEndSession:
			x, y := a.windowPos()
			a.cfg.X, a.cfg.Y = x, y
			a.saveConfig()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbar != 0 && uint32(m) == a.taskbar {
			if !a.cfg.Record {
				a.addTray()
			}
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) autorunOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func (a *app) setAutorun(on bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			_ = k.SetStringValue(runValue, `"`+exe+`"`)
			_ = k.DeleteValue(oldRunValue)
		}
	} else {
		_ = k.DeleteValue(runValue)
		_ = k.DeleteValue(oldRunValue)
	}
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	looks, _, _ := pCreatePopupMenu.Call()
	pals, _, _ := pCreatePopupMenu.Call()
	bgs, _, _ := pCreatePopupMenu.Call()
	sizeMenu, _, _ := pCreatePopupMenu.Call()
	add := func(m uintptr, flags uintptr, id uintptr, text string) {
		pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(u16(text))))
	}
	chk := func(on bool) uintptr {
		if on {
			return mfString | mfChecked
		}
		return mfString
	}
	title := "Groove " + a.version
	if a.demo {
		title += " (demo: no audio device)"
	}
	add(menu, mfString|mfGrayed, 0, title)
	add(menu, mfSeparator, 0, "")
	for i, n := range groove.LookNames {
		add(looks, chk(i == a.lookIdx()), uintptr(idLookBase+i), n)
	}
	add(menu, mfPopup, looks, "Look")
	for i, p := range groove.Palettes {
		add(pals, chk(i == a.palIdx()), uintptr(idPalBase+i), p.Name)
	}
	add(menu, mfPopup, pals, "Colors")
	for i, b := range bgNames {
		add(bgs, chk(b.Key == a.cfg.Bg), uintptr(idBgBase+i), b.Name)
	}
	add(menu, mfPopup, bgs, "Background")
	for i, s := range sizes {
		add(sizeMenu, chk(s.W == a.cfg.Size), uintptr(idSizeBase+i), s.Name)
	}
	add(menu, mfPopup, sizeMenu, "Size")
	add(menu, chk(a.cfg.Record), idRecord, "Record mode (9:16, no tray icon)")
	add(menu, chk(a.cfg.Counter), idCounter, "Combo counter")
	add(menu, chk(a.cfg.React), idReact, "Beat reactions")
	add(menu, chk(a.paused), idPause, "Pause")
	add(menu, mfSeparator, 0, "")
	add(menu, chk(a.autorunOn()), idAutorun, "Start with Windows")
	add(menu, mfString, idGitHub, "Groove on GitHub")
	add(menu, mfSeparator, 0, "")
	add(menu, mfString, idQuit, "Quit")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessage.Call(a.hwnd, 0, 0, 0)
	pDestroyMenu.Call(menu)
	if cmd != 0 {
		a.command(int(cmd))
	}
}

func (a *app) command(id int) {
	switch {
	case id == idPause:
		a.paused = !a.paused
	case id == idAutorun:
		a.setAutorun(!a.autorunOn())
	case id == idGitHub:
		pShellExecute.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(repoURL))), 0, 0, 1)
	case id == idQuit:
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case id == idCounter:
		a.cfg.Counter = !a.cfg.Counter
	case id == idReact:
		a.cfg.React = !a.cfg.React
	case id == idRecord:
		a.setRecord(!a.cfg.Record)
	case id >= idLookBase && id < idLookBase+int(groove.NumLooks):
		a.cfg.Look = groove.LookKeys[id-idLookBase]
	case id >= idPalBase && id < idPalBase+len(groove.Palettes):
		a.cfg.Palette = groove.Palettes[id-idPalBase].Key
	case id >= idBgBase && id < idBgBase+len(bgNames):
		a.cfg.Bg = bgNames[id-idBgBase].Key
	case id >= idSizeBase && id < idSizeBase+len(sizes):
		a.setSize(sizes[id-idSizeBase].W)
	}
	a.saveConfig()
	a.draw()
}

func (a *app) relayout() {
	x, y := a.windowPos()
	a.resizeCanvas()
	a.makeSurface()
	a.prev = make([]byte, len(a.bits))
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(a.w), uintptr(a.h), swpNoActivate)
}

func (a *app) setSize(w int) {
	a.cfg.Size = w
	a.relayout()
}

// setRecord switches record mode: portrait 9:16 window, no tray icon, combo
// counter on and a solid background so screen recorders get a clean frame.
func (a *app) setRecord(on bool) {
	a.cfg.Record = on
	if on {
		a.cfg.Counter = true
		if a.cfg.Bg == "transparent" {
			a.cfg.Bg = "dark"
		}
		a.delTray()
	} else {
		a.addTray()
	}
	a.relayout()
}

func (a *app) trayData() notifyIconData {
	nd := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: trayMsg, Icon: a.icon}
	nd.Size = uint32(unsafe.Sizeof(nd))
	tip, _ := windows.UTF16FromString("Groove")
	copy(nd.Tip[:], tip)
	return nd
}

func (a *app) addTray() {
	if a.icon == 0 {
		a.icon = makeIcon(iconImage(32))
	}
	nd := a.trayData()
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nd)))
}

func (a *app) delTray() {
	nd := a.trayData()
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nd)))
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
		a.icon = 0
	}
}

func iconImage(px int) *image.NRGBA {
	c := groove.NewCanvas(px, px, 3)
	pal := groove.Palettes[0]
	f := float64(px)
	c.Circle(f/2, f/2, f*0.46, pal.A)
	c.Circle(f/2, f/2, f*0.38, pal.Core)
	c.Circle(f/2, f/2, f*0.14, pal.Hi)
	return c.Downsample()
}

func makeIcon(img *image.NRGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var pp unsafe.Pointer
	colr, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&pp)), 0, 0)
	if colr == 0 {
		return 0
	}
	bits := unsafe.Slice((*byte)(pp), w*h*4)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		al := uint32(px[i+3])
		bits[i] = byte(uint32(px[i+2]) * al / 255)
		bits[i+1] = byte(uint32(px[i+1]) * al / 255)
		bits[i+2] = byte(uint32(px[i]) * al / 255)
		bits[i+3] = px[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, MaskBmp: mask, Color: colr}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(colr)
	pDeleteObject.Call(mask)
	return icon
}

// migrateAutorun copies the startup entry of older versions (the old value
// name) to the new name once. It never overwrites the new value and leaves
// the old one in place; switching Start with Windows off or on removes it.
func migrateAutorun() {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_, _ = migrate.CopyValueOnce(
		func(n string) (string, bool) { v, _, err := k.GetStringValue(n); return v, err == nil },
		func(n, v string) error { return k.SetStringValue(n, v) },
		oldRunValue, runValue)
}
