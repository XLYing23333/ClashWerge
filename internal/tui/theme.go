package tui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// palette binds lipgloss colors and exact matching ANSI background sequences
// for a single terminal color profile so TrueColor, ANSI256, and ANSI16 never drift.
type palette struct {
	screenBG   color.Color
	cardBG     color.Color
	zebraBG    color.Color
	rowSelBG   color.Color
	rowFocusBG color.Color
	chipBG     color.Color
	disabledBG color.Color

	bgScreenSeq   string
	bgCardSeq     string
	bgZebraSeq    string
	bgRowSelSeq   string
	bgRowFocusSeq string
}

var (
	// Authentic Atom One Dark palette for TrueColor terminals (including SSH after XTGETTCAP RGB/Tc).
	paletteTrueColor = palette{
		screenBG:      lipgloss.Color("#282c34"),
		cardBG:        lipgloss.Color("#21252b"),
		zebraBG:       lipgloss.Color("#252a32"),
		rowSelBG:      lipgloss.Color("#2c384a"),
		rowFocusBG:    lipgloss.Color("#334663"),
		chipBG:        lipgloss.Color("#323842"),
		disabledBG:    lipgloss.Color("#323842"),
		bgScreenSeq:   "\x1b[48;2;40;44;52m",
		bgCardSeq:     "\x1b[48;2;33;37;43m",
		bgZebraSeq:    "\x1b[48;2;37;42;50m",
		bgRowSelSeq:   "\x1b[48;2;44;56;74m",
		bgRowFocusSeq: "\x1b[48;2;51;70;99m",
	}

	// Explicit neutral gray ramp for legacy 256-color-only terminals (avoids RGB->17 blue drift).
	paletteANSI256 = palette{
		screenBG:      lipgloss.ANSIColor(235),
		cardBG:        lipgloss.ANSIColor(234),
		zebraBG:       lipgloss.ANSIColor(235),
		rowSelBG:      lipgloss.ANSIColor(237),
		rowFocusBG:    lipgloss.ANSIColor(238),
		chipBG:        lipgloss.ANSIColor(237),
		disabledBG:    lipgloss.ANSIColor(237),
		bgScreenSeq:   "\x1b[48;5;235m",
		bgCardSeq:     "\x1b[48;5;234m",
		bgZebraSeq:    "\x1b[48;5;235m",
		bgRowSelSeq:   "\x1b[48;5;237m",
		bgRowFocusSeq: "\x1b[48;5;238m",
	}

	// Legacy 16-color / non-color fallback uses the terminal's native background.
	paletteANSI16 = palette{
		chipBG:     lipgloss.Color("8"),
		disabledBG: lipgloss.Color("8"),
		rowSelBG:   lipgloss.Color("8"),
		rowFocusBG: lipgloss.Color("8"),
	}
)

func paletteFor(p colorprofile.Profile) palette {
	switch p {
	case colorprofile.TrueColor:
		return paletteTrueColor
	case colorprofile.ANSI, colorprofile.ASCII, colorprofile.NoTTY:
		return paletteANSI16
	default:
		return paletteANSI256
	}
}

// Foreground & accent colors (shared across profiles).
var (
	colTextMain   = lipgloss.Color("#abb2bf")
	colTextBright = lipgloss.Color("#e6edf3")
	colTextMuted  = lipgloss.Color("#5c6370")
	colTextDark   = lipgloss.Color("#11161d")

	colBrandBorder = lipgloss.Color("#528bff")
	colCardBorder  = lipgloss.Color("#3e4451")
	colBlue        = lipgloss.Color("#61afef")
	colPrimaryBG   = lipgloss.Color("#1f6feb")
	colPrimaryFoc  = lipgloss.Color("#4a90ff")
	colGreen       = lipgloss.Color("#98c379")
	colSuccessBG   = lipgloss.Color("#38b861")
	colSuccessFoc  = lipgloss.Color("#52d67a")
	colRed         = lipgloss.Color("#e06c75")
	colErrorBG     = lipgloss.Color("#c94053")
	colErrorFoc    = lipgloss.Color("#e55b6e")
	colYellow      = lipgloss.Color("#e5c07b")
	colWarningBG   = lipgloss.Color("#e5991d")
	colWarningFoc  = lipgloss.Color("#f5b23b")
	colCyan        = lipgloss.Color("#56b6c2")
	colInfoBG      = lipgloss.Color("#3a9ba5")
	colInfoFoc     = lipgloss.Color("#56b6c2")
	colMagenta     = lipgloss.Color("#c678dd")
)

const sgrReset = "\x1b[0m"

// fillOpaqueBG pads text to exact width and re-applies bgSeq after any internal ANSI reset,
// eliminating transparent gaps in transparent terminals.
func fillOpaqueBG(text string, width int, bgSeq string) string {
	if width < 1 {
		return ""
	}
	padded := pad(text, width)
	if bgSeq == "" {
		return padded
	}
	replaced := strings.ReplaceAll(padded, "\x1b[0m", "\x1b[0m"+bgSeq)
	replaced = strings.ReplaceAll(replaced, "\x1b[m", "\x1b[m"+bgSeq)
	replaced = strings.ReplaceAll(replaced, "\x1b[49m", bgSeq)
	return bgSeq + replaced + sgrReset
}

type btnVariant int

const (
	varPrimary btnVariant = iota
	varSuccess
	varError
	varWarning
	varInfo
)

var (
	stMain    = lipgloss.NewStyle().Foreground(colTextMain)
	stBright  = lipgloss.NewStyle().Foreground(colTextBright).Bold(true)
	stMuted   = lipgloss.NewStyle().Foreground(colTextMuted)
	stTitle   = lipgloss.NewStyle().Foreground(colBlue).Bold(true)
	stGreen   = lipgloss.NewStyle().Foreground(colGreen).Bold(true)
	stRed     = lipgloss.NewStyle().Foreground(colRed).Bold(true)
	stYellow  = lipgloss.NewStyle().Foreground(colYellow).Bold(true)
	stCyan    = lipgloss.NewStyle().Foreground(colCyan).Bold(true)
	stMagenta = lipgloss.NewStyle().Foreground(colMagenta).Bold(true)
	stBlue    = lipgloss.NewStyle().Foreground(colBlue).Bold(true)
)

var shanghaiLoc = loadShanghaiLoc()

func loadShanghaiLoc() *time.Location {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		return loc
	}
	return time.FixedZone("CST", 8*3600)
}

func formatShanghaiTime(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "—" {
		return "never"
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return clip(raw, 19)
	}
	return t.In(shanghaiLoc).Format("2006-01-02 15:04:05")
}

func formatDelayCell(delay any, width int, zh bool) string {
	text := "-"
	st := stMuted
	if n, ok := delay.(int); ok {
		switch {
		case n < 0:
			if zh {
				text = "超时"
			} else {
				text = "Timeout"
			}
			st = stRed
		case n <= 150:
			text = fmt.Sprintf("%d ms", n)
			st = stGreen
		case n <= 400:
			text = fmt.Sprintf("%d ms", n)
			st = stYellow
		default:
			text = fmt.Sprintf("%d ms", n)
			st = stRed
		}
	}
	text = clip(text, width)
	padLeft := max(0, width-ansi.StringWidth(text))
	return strings.Repeat(" ", padLeft) + st.Render(text)
}

func formatStatusBar(pal palette, message string, failed bool, width int, zh bool) string {
	lower := strings.ToLower(message)
	prefix := stCyan.Render(" ℹ INFO ")
	if zh {
		prefix = stCyan.Render(" ℹ 信息 ")
	}
	switch {
	case failed || containsAny(lower, "failed", "unable", "error", "must", "missing", "invalid", "requires root", "refusing", "失败", "错误"):
		if zh {
			prefix = stRed.Render(" ❌ 失败 ")
		} else {
			prefix = stRed.Render(" ❌ FAILED ")
		}
	case containsAny(lower, "select ", "not listening", "reload failed", "unavailable", "review", "请先", "检查"):
		if zh {
			prefix = stYellow.Render(" ⚠ 提示 ")
		} else {
			prefix = stYellow.Render(" ⚠ NOTICE ")
		}
	case containsAny(lower, "started", "stopped", "restarted", "saved", "enabled", "disabled", "updated", "deleted", "using", "selected", "complete", "switched", "loaded", "refreshed", "applied", "reloaded", "added", "removed", "完成", "已切换"):
		if zh {
			prefix = stGreen.Render(" ✅ 成功 ")
		} else {
			prefix = stGreen.Render(" ✅ SUCCESS ")
		}
	}
	content := prefix + stMain.Render(safe(message))
	return fillOpaqueBG(content, width, pal.bgCardSeq)
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func buttonColors(pal palette, v btnVariant, focused, disabled bool) (bg, fg color.Color) {
	if disabled {
		return pal.disabledBG, colTextMuted
	}
	switch v {
	case varSuccess:
		if focused {
			return colSuccessFoc, colTextDark
		}
		return colSuccessBG, colTextDark
	case varError:
		if focused {
			return colErrorFoc, colTextBright
		}
		return colErrorBG, colTextBright
	case varWarning:
		if focused {
			return colWarningFoc, colTextDark
		}
		return colWarningBG, colTextDark
	case varInfo:
		if focused {
			return colInfoFoc, colTextDark
		}
		return colInfoBG, colTextDark
	default:
		if focused {
			return colPrimaryFoc, colTextBright
		}
		return colPrimaryBG, colTextBright
	}
}

// renderSolidButton renders a Textual-style 3-row solid color button (or 1-row pill when compact).
func renderSolidButton(pal palette, label string, v btnVariant, focused, disabled, tall bool, maxW int) ([]string, int) {
	txt := safe(label)
	if focused {
		txt = "▸ " + txt
	}
	if !tall {
		inner := clip(" "+txt+" ", max(3, maxW))
		bg, fg := buttonColors(pal, v, focused, disabled)
		st := lipgloss.NewStyle().Background(bg).Foreground(fg).Bold(!disabled)
		rendered := st.Render(inner)
		return []string{rendered}, ansi.StringWidth(inner)
	}
	minW := max(12, ansi.StringWidth(txt)+4)
	w := min(minW, max(4, maxW))
	bg, fg := buttonColors(pal, v, focused, disabled)
	lineSt := lipgloss.NewStyle().Background(bg).Foreground(fg).Bold(!disabled).Width(w).Align(lipgloss.Center)
	blank := lipgloss.NewStyle().Background(bg).Width(w).Render("")
	mid := lineSt.Render(clip(txt, max(1, w-2)))
	return []string{blank, mid, blank}, w
}

// renderInlineChip renders a crisp 1-row inline selector chip (for group/mode/sort bars).
func renderInlineChip(pal palette, label string, active, focused, disabled bool, v btnVariant, maxW int) (string, int) {
	txt := safe(label)
	switch {
	case active && focused:
		txt = "▸ ● " + txt
	case active:
		txt = "● " + txt
	case focused:
		txt = "▸ " + txt
	}
	inner := clip(" "+txt+" ", max(3, maxW))
	var bg, fg color.Color
	switch {
	case disabled:
		bg, fg = pal.disabledBG, colTextMuted
	case active:
		bg, fg = buttonColors(pal, v, focused, false)
	case focused:
		bg, fg = pal.rowFocusBG, colTextBright
	default:
		bg, fg = pal.chipBG, colTextMain
	}
	st := lipgloss.NewStyle().Background(bg).Foreground(fg).Bold(active || focused)
	return st.Render(inner), ansi.StringWidth(inner)
}

// renderTitledCardBox wraps lines in a rounded Atom One Dark card with an optional title embedded in the top border.
func renderTitledCardBox(pal palette, title string, lines []string, width int, borderCol color.Color) []string {
	if width < 6 {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = fillOpaqueBG(l, width, pal.bgCardSeq)
		}
		return out
	}
	innerW := max(1, width-4)
	borderSt := lipgloss.NewStyle().Foreground(borderCol)
	titleSt := lipgloss.NewStyle().Foreground(colBlue).Bold(true)
	if pal.cardBG != nil {
		borderSt = borderSt.Background(pal.cardBG)
		titleSt = titleSt.Background(pal.cardBG)
	}
	var top string
	if strings.TrimSpace(title) == "" || width < 14 {
		top = borderSt.Render("╭" + strings.Repeat("─", width-2) + "╮")
	} else {
		clippedTitle := clip(" "+safe(title)+" ", max(1, width-6))
		titleW := ansi.StringWidth(clippedTitle)
		rightDash := max(1, width-3-titleW)
		top = borderSt.Render("╭─") + titleSt.Render(clippedTitle) + borderSt.Render(strings.Repeat("─", rightDash)+"╮")
	}
	bot := borderSt.Render("╰" + strings.Repeat("─", width-2) + "╯")
	leftB := borderSt.Render("│")
	rightB := borderSt.Render("│")
	padSp := " "
	if pal.bgCardSeq != "" {
		padSp = pal.bgCardSeq + " " + sgrReset
	}

	out := make([]string, 0, len(lines)+2)
	out = append(out, top)
	for _, l := range lines {
		inner := fillOpaqueBG(l, innerW, pal.bgCardSeq)
		out = append(out, leftB+padSp+inner+padSp+rightB)
	}
	out = append(out, bot)
	return out
}

// renderCardBox wraps lines in a rounded Atom One Dark card, guaranteed <= width per line and 100% opaque.
func renderCardBox(pal palette, lines []string, width int, borderCol color.Color) []string {
	return renderTitledCardBox(pal, "", lines, width, borderCol)
}

func renderHeaderBar(pal palette, width int, now time.Time, badge string) []string {
	clock := now.Format("15:04:05")
	leftPlain := "[" + badge + "]"
	titlePlain := "◆ ClashWerge"
	rightPlain := clock

	buildContent := func(w int) string {
		leftW := ansi.StringWidth(leftPlain)
		rightW := ansi.StringWidth(rightPlain)
		titleW := ansi.StringWidth(titlePlain)
		if w < leftW+titleW+rightW+2 {
			compact := stTitle.Render("◆ ClashWerge") + stMuted.Render(" ["+badge+"]")
			cw := ansi.StringWidth("◆ ClashWerge [" + badge + "]")
			if w < cw+rightW+1 {
				return clip(stTitle.Render("◆ ClashWerge")+" "+stTextMain(rightPlain), w)
			}
			return compact + strings.Repeat(" ", max(1, w-cw-rightW)) + stTextMain(rightPlain)
		}
		leftStyled := stMuted.Render(leftPlain)
		titleStyled := stTitle.Render("◆ ClashWerge") + stMuted.Render(strings.TrimPrefix(titlePlain, "◆ ClashWerge"))
		centerStart := (w - titleW) / 2
		if centerStart < leftW+1 {
			centerStart = leftW + 1
		}
		padL := max(1, centerStart-leftW)
		padR := max(1, w-leftW-padL-titleW-rightW)
		return leftStyled + strings.Repeat(" ", padL) + titleStyled + strings.Repeat(" ", padR) + stTextMain(rightPlain)
	}

	if width < 40 {
		return []string{fillOpaqueBG(" "+buildContent(max(1, width-2)), width, pal.bgCardSeq)}
	}
	innerW := max(1, width-4)
	return renderCardBox(pal, []string{buildContent(innerW)}, width, colBrandBorder)
}

func stTextMain(s string) string { return stMain.Render(s) }
