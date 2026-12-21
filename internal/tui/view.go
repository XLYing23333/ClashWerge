package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/XLYing23333/ClashWerge/internal/app"
	"github.com/charmbracelet/x/ansi"
)

type hit struct {
	id        string
	left, end int
	row       int
	bottom    int
	disabled  bool
}

type surface struct {
	width int
	pal   palette
	lines []string
	hits  []hit
}

type button struct {
	id, label string
	disabled  bool
	variant   btnVariant
}

func clip(text string, width int) string {
	if width < 1 {
		return ""
	}
	return ansi.Truncate(text, width, "…")
}

func pad(text string, width int) string {
	text = clip(text, width)
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func (s *surface) line(text string) {
	s.lines = append(s.lines, fillOpaqueBG(text, s.width, s.pal.bgScreenSeq))
}

func (s *surface) rawLine(text string) {
	s.lines = append(s.lines, clip(text, s.width))
}

func (s *surface) card(lines []string, borderCol interface{ RGBA() (uint32, uint32, uint32, uint32) }) {
	for _, l := range renderCardBox(s.pal, lines, s.width, borderCol) {
		s.rawLine(l)
	}
}

func (s *surface) titledCard(title string, lines []string, borderCol interface{ RGBA() (uint32, uint32, uint32, uint32) }) {
	for _, l := range renderTitledCardBox(s.pal, title, lines, s.width, borderCol) {
		s.rawLine(l)
	}
}

type inlineChip struct {
	id, label string
	active    bool
	disabled  bool
	variant   btnVariant
}

// inlineChipRow renders a horizontal row of clickable chips with 2-space gaps.
// When chips exceed available width, it windows around the active or focused chip and adds ◀/▶ indicators.
func (s *surface) inlineChipRow(focus, prefix string, chips ...inlineChip) {
	if len(chips) == 0 {
		return
	}
	type renderedChip struct {
		c   inlineChip
		str string
		w   int
	}
	items := make([]renderedChip, 0, len(chips))
	maxChipW := max(6, s.width-ansi.StringWidth(prefix)-8)
	anchor := 0
	for i, c := range chips {
		str, w := renderInlineChip(s.pal, c.label, c.active, c.id == focus, c.disabled, c.variant, maxChipW)
		items = append(items, renderedChip{c: c, str: str, w: w})
		if c.id == focus {
			anchor = i
		} else if c.active && anchor == 0 {
			anchor = i
		}
	}

	prefixW := ansi.StringWidth(prefix)
	avail := max(8, s.width-prefixW-2)

	// Measure total width of all items with 2-space gaps
	totalW := 0
	for i, it := range items {
		if i > 0 {
			totalW += 2
		}
		totalW += it.w
	}

	start, end := 0, len(items)
	if totalW > avail {
		// Window around anchor reserving up to 4 cols for "◀ " and " ▶"
		budget := max(6, avail-4)
		used := items[anchor].w
		start, end = anchor, anchor+1
		for {
			expanded := false
			if end < len(items) && used+2+items[end].w <= budget {
				used += 2 + items[end].w
				end++
				expanded = true
			}
			if start > 0 && used+2+items[start-1].w <= budget {
				used += 2 + items[start-1].w
				start--
				expanded = true
			}
			if !expanded {
				break
			}
		}
	}

	rowIdx := len(s.lines)
	var b strings.Builder
	b.WriteString(" ")
	x := 1
	if prefix != "" {
		b.WriteString(stMuted.Render(prefix))
		x += prefixW
	}
	if start > 0 {
		b.WriteString(stMuted.Render("◀ "))
		x += 2
	}
	for i := start; i < end; i++ {
		if i > start {
			b.WriteString("  ")
			x += 2
		}
		it := items[i]
		s.hits = append(s.hits, hit{
			id:       it.c.id,
			left:     x,
			end:      x + it.w,
			row:      rowIdx,
			bottom:   rowIdx,
			disabled: it.c.disabled,
		})
		b.WriteString(it.str)
		x += it.w
	}
	if end < len(items) {
		b.WriteString(stMuted.Render(" ▶"))
	}
	s.line(b.String())
}

func (s *surface) heading(text string) { s.line(" " + stTitle.Render(text)) }

func (s *surface) solidControls(focus string, tall bool, buttons ...button) {
	if len(buttons) == 0 {
		return
	}
	type placed struct {
		b     button
		lines []string
		w     int
	}
	var rowItems []placed
	flushRow := func() {
		if len(rowItems) == 0 {
			return
		}
		baseRow := len(s.lines)
		rowH := len(rowItems[0].lines)
		x := 1
		combined := make([]string, rowH)
		for i := range combined {
			combined[i] = " "
		}
		for idx, it := range rowItems {
			if idx > 0 {
				for r := 0; r < rowH; r++ {
					combined[r] += "  "
				}
				x += 2
			}
			s.hits = append(s.hits, hit{
				id:       it.b.id,
				left:     x,
				end:      x + it.w,
				row:      baseRow,
				bottom:   baseRow + rowH - 1,
				disabled: it.b.disabled,
			})
			for r := 0; r < rowH; r++ {
				combined[r] += it.lines[r]
			}
			x += it.w
		}
		for _, l := range combined {
			s.line(l)
		}
		rowItems = nil
	}

	curX := 1
	for _, b := range buttons {
		lines, w := renderSolidButton(s.pal, b.label, b.variant, b.id == focus, b.disabled, tall, max(4, s.width-2))
		gap := 0
		if len(rowItems) > 0 {
			gap = 2
		}
		if len(rowItems) > 0 && curX+gap+w > s.width {
			flushRow()
			curX = 1
			gap = 0
		}
		rowItems = append(rowItems, placed{b: b, lines: lines, w: w})
		curX += gap + w
	}
	flushRow()
}

func (s *surface) controls(focus string, buttons ...button) {
	s.solidControls(focus, false, buttons...)
}

func (s *surface) row(id, text string, selected, focused bool, idx int) {
	bgSeq := s.pal.bgCardSeq
	fg := stMain
	switch {
	case selected && focused:
		bgSeq = s.pal.bgRowFocusSeq
		fg = stBright
	case selected:
		bgSeq = s.pal.bgRowSelSeq
		fg = stBlue
	case idx%2 == 1:
		bgSeq = s.pal.bgZebraSeq
	}
	rowIdx := len(s.lines)
	s.hits = append(s.hits, hit{id: id, left: 0, end: s.width, row: rowIdx, bottom: rowIdx})
	s.rawLine(fillOpaqueBG(fg.Render(text), s.width, bgSeq))
}

func (m *model) tallButtons() bool { return m.width >= 56 && m.height >= 18 }

func (m *model) headerHeight(width int) int {
	h := 1 // tabs
	if width < 40 {
		h++
	} else {
		h += 3 // single 3-row rounded title bar
	}
	if m.height >= 14 {
		h++ // divider
	}
	return h
}

func (m *model) dynamicTableHeight(usedBodyLines int) int {
	avail := m.height - m.headerHeight(max(1, m.width)) - 2 // 2 footer lines
	return max(4, avail-usedBodyLines)
}

func (m *model) header(width int) surface {
	pal := paletteFor(m.profile)
	s := surface{width: width, pal: pal}
	now := m.now
	if now.IsZero() {
		now = time.Now()
	}

	// 1. Single-layer Title & Clock Header Bar
	badge := "user"
	if os.Geteuid() == 0 {
		badge = "root"
	}
	if netMode := value(m.data.dashboard["network_mode"]); netMode != "—" {
		badge += " · " + netMode
	}
	for _, l := range renderHeaderBar(pal, width, now, badge) {
		s.rawLine(l)
	}

	// 2. Tabs
	labels := m.pageLabels(width < 60)
	var tabLine strings.Builder
	tabLine.WriteString(" ")
	x := 1
	tabRow := len(s.lines)
	for i, label := range labels {
		id := fmt.Sprintf("tab-%d", i)
		active := m.page == page(i)
		focused := m.focus == id
		raw := " " + label + " "
		w := ansi.StringWidth(raw)
		if x+w > width {
			break
		}
		var st lipgloss.Style
		switch {
		case active && focused:
			st = lipgloss.NewStyle().Background(colPrimaryFoc).Foreground(colTextBright).Bold(true)
		case active:
			st = lipgloss.NewStyle().Background(colPrimaryBG).Foreground(colTextBright).Bold(true)
		case focused:
			st = lipgloss.NewStyle().Background(pal.rowFocusBG).Foreground(colBlue).Bold(true)
		default:
			st = lipgloss.NewStyle().Foreground(colTextMuted)
		}
		s.hits = append(s.hits, hit{id: id, left: x, end: x + w, row: tabRow, bottom: tabRow})
		tabLine.WriteString(st.Render(raw))
		tabLine.WriteString(" ")
		x += w + 1
	}
	s.line(tabLine.String())
	if m.height >= 14 {
		s.line(stMuted.Render(strings.Repeat("─", width)))
	}
	return s
}

func (m *model) body(width int) surface {
	s := surface{width: width, pal: paletteFor(m.profile)}
	if m.dialog != nil {
		m.drawDialog(&s)
		return s
	}
	switch m.page {
	case dashboard:
		m.drawDashboard(&s)
	case network:
		m.drawNetwork(&s)
	case subscriptions:
		m.drawSubscriptions(&s)
	case nodes:
		m.drawNodes(&s)
	case rulesPage:
		m.drawRules(&s)
	}
	return s
}

func (m *model) drawDashboard(s *surface) {
	d := m.data.dashboard
	active := d["active"] == true
	activeStr := stYellow.Render(m.tr("False", "否"))
	if active {
		activeStr = stGreen.Render(m.tr("True", "是"))
	} else if d == nil {
		activeStr = stMuted.Render(m.tr("Loading…", "加载中…"))
	}

	s.line("")
	s.line(" " + stMain.Render(m.tr("Active: ", "运行: ")) + activeStr +
		stMuted.Render("  |  ") + stMain.Render(m.tr("Mode: ", "模式: ")) + stCyan.Render(value(d["mode"])) +
		stMuted.Render("  |  ") + stMain.Render(m.tr("Network: ", "网络: ")) + stMagenta.Render(value(d["network_mode"])) +
		stMuted.Render("  |  ") + stMain.Render(m.tr("Proxy: ", "代理: ")) + stBlue.Render(value(d["proxy_host"])+":"+value(d["proxy_port"])))
	nodeVal := value(d["node"])
	if m.isZH() && nodeVal == "No node selected" {
		nodeVal = "未选择"
	}
	s.line(" " + stMain.Render(m.tr("Sub: ", "订阅: ")) + stMagenta.Render(value(d["subscription"])) +
		stMuted.Render("  |  ") + stMain.Render(m.tr("Node: ", "节点: ")) + stGreen.Render(nodeVal))
	s.line("")

	// Responsive nvitop-style Traffic Monitor Card that expands/shrinks with terminal height & width
	availBodyH := max(10, m.height-m.headerHeight(s.width)-2)
	btnH := 1
	if m.tallButtons() {
		btnH = 3
	}
	core := m.data.core
	fixedH := 4 + (btnH + 1) + 5 // status(4) + actions + core(info + blank + btns + bottom margin)
	if core.Release != nil {
		fixedH++
		if core.Release.CustomPath {
			fixedH++
		}
	}
	if core.Phase != "" {
		fixedH++
	}
	if core.Error != "" {
		fixedH++
	}
	if len(m.aiProbes) > 0 {
		if s.width-4 >= 68 {
			fixedH += (len(m.aiProbes)+1)/2 + 3
		} else {
			fixedH += len(m.aiProbes) + 3
		}
	}
	chartCardBudget := availBodyH - fixedH
	chartInnerW := max(12, s.width-4)
	chartLines := m.renderTrafficPanel(chartInnerW, chartCardBudget)
	s.titledCard(m.tr("Live Traffic", "实时流量"), chartLines, colCardBorder)
	s.line("")

	// Solid 3-row colored action buttons
	s.solidControls(m.focus, m.tallButtons(),
		button{"start", m.tr("Start", "启动"), m.busy || active, varSuccess},
		button{"stop", m.tr("Stop", "停止"), m.busy || !active, varError},
		button{"restart", m.tr("Restart", "重启"), m.busy || !active, varWarning},
		button{"check-ai", m.tr("Connectivity", "常用连通性诊断"), m.busy, varPrimary},
		button{"toggle-lang", "en/文", m.busy, varInfo},
	)
	s.line("")
	s.line(" " + stMuted.Render(m.tr("Core: ", "内核: ")) + stMain.Render(value(d["core_version"])))
	s.line("")

	// Core update buttons
	s.controls(m.focus,
		button{"check-core", m.tr("Check Update", "检查更新"), m.busy || core.Running, varPrimary},
		button{"update-core", m.tr("Update Core", "更新内核"), m.busy || core.Running || (core.Release != nil && (core.Release.CustomPath || !core.Release.Available)), varWarning},
	)
	if core.Release != nil {
		s.line(" " + stMuted.Render(m.tr("Latest: ", "最新: ")) + stCyan.Render(value(core.Release.Latest)) +
			stMuted.Render(m.tr("  |  Installed: ", "  |  当前: ")) + stMain.Render(value(core.Release.Current)))
		if core.Release.CustomPath {
			s.line(" " + stYellow.Render(m.tr("Custom core path.", "自定义内核路径。")))
		}
	}
	if core.Phase != "" {
		s.line(" " + stCyan.Render(m.tr("Core update: ", "内核更新: ")+value(core.Phase)))
	}
	if core.Error != "" {
		s.line(" " + stRed.Render(safe(core.Error)))
	}

	// Common Connectivity Probe results (2-column layout when terminal is wide enough)
	if len(m.aiProbes) > 0 {
		s.line("")
		innerW := max(12, s.width-4)
		formatProbe := func(p app.AIProbe, colW int) string {
			if p.OK {
				line := fmt.Sprintf(" %s %-12s  HTTP %d  %s",
					stGreen.Render("✓"), clip(p.Name, 12), p.StatusCode, stCyan.Render(fmt.Sprintf("%d ms", p.LatencyMs)))
				return pad(line, colW)
			}
			errText := p.Error
			if errText == "" {
				errText = fmt.Sprintf("HTTP %d", p.StatusCode)
			}
			line := fmt.Sprintf(" %s %-12s  %s",
				stRed.Render("✗"), clip(p.Name, 12), stRed.Render(safe(errText)))
			return pad(line, colW)
		}
		var lines []string
		if innerW >= 68 {
			colGap := 4
			colW := (innerW - colGap) / 2
			rows := (len(m.aiProbes) + 1) / 2
			for r := 0; r < rows; r++ {
				left := formatProbe(m.aiProbes[r], colW)
				right := ""
				if r+rows < len(m.aiProbes) {
					right = strings.Repeat(" ", colGap) + formatProbe(m.aiProbes[r+rows], colW)
				}
				lines = append(lines, left+right)
			}
		} else {
			for _, p := range m.aiProbes {
				lines = append(lines, formatProbe(p, innerW))
			}
		}
		s.titledCard(m.tr("Common Connectivity", "常用连通性诊断"), lines, colCardBorder)
	}
}

func (m *model) renderTrafficPanel(innerW, cardBudget int) []string {
	// Card borders take 2 lines; compact mode when inner budget < 7 lines.
	innerBudget := cardBudget - 2
	if innerBudget < 7 || innerW < 34 {
		upLine := trafficChartLine(m.tr("▲ UP  ", "▲ 上传"), m.tx, innerW, stGreen)
		downLine := trafficChartLine(m.tr("▼ DOWN", "▼ 下载"), m.rx, innerW, stBlue)
		if innerBudget >= 4 {
			return []string{"", downLine, upLine, ""}
		}
		return []string{downLine, upLine}
	}
	// Multi-row nvitop-style stacked area graphs: 2 headers + 1 divider + 2*seriesH rows
	seriesH := min(8, max(2, (innerBudget-3)/2))
	var lines []string
	lines = append(lines, multiRowTrafficSeries(m.tr("▼ DOWN", "▼ 下载"), m.rx, innerW, seriesH, stBlue)...)
	lines = append(lines, stMuted.Render(strings.Repeat("─", innerW)))
	lines = append(lines, multiRowTrafficSeries(m.tr("▲ UP  ", "▲ 上传"), m.tx, innerW, seriesH, stGreen)...)
	return lines
}

func multiRowTrafficSeries(label string, history []int, width, rows int, colorStyle lipgloss.Style) []string {
	peak := 0
	for _, n := range history {
		if n > peak {
			peak = n
		}
	}
	scaleMax := max(1024, peak) // at least 1 KB/s scale so idle traffic stays flat at baseline
	curStr := formatRateVal(latestRate(history))
	peakStr := formatRateVal(peak)

	leftHdr := colorStyle.Render(label) + stMuted.Render("  cur ") + colorStyle.Render(curStr)
	rightHdr := stMuted.Render("peak ") + stMain.Render(peakStr)
	gap := max(1, width-ansi.StringWidth(leftHdr)-ansi.StringWidth(rightHdr))
	hdrLine := leftHdr + strings.Repeat(" ", gap) + rightHdr

	axisW := 10
	plotW := max(8, width-axisW-2)
	start := max(0, len(history)-plotW)
	visible := history[start:]
	padZeros := max(0, plotW-len(visible))

	// Build normalized values [0..rows*8] for 8-level vertical sub-pixel resolution per row
	samples := make([]int, plotW)
	totalLevels := rows * 8
	for i, n := range visible {
		if n <= 0 {
			continue
		}
		lvl := int(float64(n) / float64(scaleMax) * float64(totalLevels))
		if lvl < 1 {
			lvl = 1
		}
		if lvl > totalLevels {
			lvl = totalLevels
		}
		samples[padZeros+i] = lvl
	}

	blocks := []rune(" ▁▂▃▄▅▆▇█")
	out := make([]string, 0, rows+1)
	out = append(out, hdrLine)
	for r := rows - 1; r >= 0; r-- {
		rowBase := r * 8
		var bar strings.Builder
		for _, lvl := range samples {
			rem := lvl - rowBase
			switch {
			case rem >= 8:
				bar.WriteRune('█')
			case rem > 0:
				bar.WriteRune(blocks[rem])
			case r == 0:
				bar.WriteRune('▁')
			default:
				bar.WriteRune(' ')
			}
		}
		var tick string
		switch {
		case r == rows-1:
			tick = formatRateVal(scaleMax)
		case r == 0:
			tick = "0 B/s"
		case rows >= 4 && r == rows/2:
			tick = formatRateVal(scaleMax / 2)
		default:
			tick = ""
		}
		axisLabel := fmt.Sprintf("%*s", axisW, clip(tick, axisW))
		var rowStr string
		if r == 0 && peak == 0 {
			rowStr = stMuted.Render(bar.String()) + "  " + stMuted.Render(axisLabel)
		} else {
			rowStr = colorStyle.Render(bar.String()) + "  " + stMuted.Render(axisLabel)
		}
		out = append(out, rowStr)
	}
	return out
}

func latestRate(history []int) int {
	if len(history) == 0 {
		return 0
	}
	return history[len(history)-1]
}

func formatRateVal(n int) string {
	v := float64(max(0, n))
	if v < 1024 {
		return fmt.Sprintf("%.0f B/s", v)
	}
	if v < 1024*1024 {
		return fmt.Sprintf("%.1f KB/s", v/1024)
	}
	return fmt.Sprintf("%.2f MB/s", v/(1024*1024))
}

func trafficChartLine(label string, history []int, width int, colorStyle lipgloss.Style) string {
	rateStr := fmt.Sprintf("%10s", formatRate(history))
	labelW := ansi.StringWidth(label)
	rateW := ansi.StringWidth(rateStr)
	chartW := max(6, width-labelW-rateW-4)
	levels := []rune("▁▂▃▄▅▆▇█")
	peak := 1
	for _, n := range history {
		peak = max(peak, n)
	}
	start := max(0, len(history)-chartW)
	visible := history[start:]
	padZeros := max(0, chartW-len(visible))
	var bars strings.Builder
	for i := 0; i < padZeros; i++ {
		bars.WriteRune('▁')
	}
	for _, n := range visible {
		if n <= 0 {
			bars.WriteRune('▁')
		} else {
			idx := int(float64(n) / float64(peak) * float64(len(levels)-1))
			idx = min(len(levels)-1, max(0, idx))
			bars.WriteRune(levels[idx])
		}
	}
	return colorStyle.Render(label) + "  " + stMain.Render(bars.String()) + "  " + colorStyle.Render(rateStr)
}

func formatRate(history []int) string {
	if len(history) == 0 {
		return "0 B/s"
	}
	n := float64(history[len(history)-1])
	if n < 1024 {
		return fmt.Sprintf("%.0f B/s", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB/s", n/1024)
	}
	return fmt.Sprintf("%.2f MB/s", n/(1024*1024))
}

func (m *model) onOff(b bool) string {
	if b {
		return stGreen.Render(m.tr("Enabled", "已启用"))
	}
	return stYellow.Render(m.tr("Disabled", "已禁用"))
}

func (m *model) drawNetwork(s *surface) {
	n := m.data.network
	p, _ := n["proxy"].(map[string]any)
	t, _ := n["tun"].(map[string]any)
	isTun := n["mode"] == "tun"

	s.line("")
	modeSt := stCyan
	if isTun {
		modeSt = stMagenta
	}
	s.titledCard(m.tr("Network Mode", "网络模式"), []string{
		stMain.Render(m.tr("Mode: ", "模式: ")) + modeSt.Render(value(n["mode"])) +
			stMuted.Render(m.tr("  (default: system · TUN: sudo)", "  (默认 system · TUN 需 sudo)")),
	}, colCardBorder)
	s.line("")
	s.solidControls(m.focus, m.tallButtons(),
		button{"system", m.tr("System", "系统代理"), m.busy || n == nil || n["mode"] == "system", varPrimary},
		button{"tun", m.tr("TUN", "TUN 模式"), m.busy || n == nil || isTun, varWarning},
	)

	s.line("")
	listenStr := stYellow.Render(m.tr("No", "否"))
	if p["port_listening"] == true {
		listenStr = stGreen.Render(m.tr("Yes", "是"))
	}
	envStr := stYellow.Render(m.tr("missing", "未生成"))
	if p["env_exists"] == true {
		envStr = stGreen.Render(m.tr("present", "已生成"))
	}
	bypassMax := max(16, s.width-38)
	bypassVal := clip(value(p["no_proxy"]), bypassMax)
	proxyLines := []string{
		stMain.Render(m.tr("Status: ", "状态: ")) + m.onOff(p["enabled"] == true) +
			stMuted.Render("  |  ") + stMain.Render(m.tr("Listening: ", "监听: ")) + listenStr +
			stMain.Render(" ") + stBlue.Render(value(p["host"])+":"+value(p["port"])),
		stMain.Render(m.tr("Env: ", "环境文件: ")) + envStr + stMuted.Render("  |  ") + stMain.Render(m.tr("Bypass: ", "绕过: ")) + stMuted.Render(bypassVal),
		stMuted.Render(m.tr("Shell: ", "加载: ")) + stCyan.Render("source "+value(p["env_file"])),
	}
	if isTun {
		proxyLines = append(proxyLines, stYellow.Render(m.tr("Disabled in TUN mode.", "TUN 模式下已禁用。")))
	}
	s.titledCard(m.tr("System Proxy", "系统代理"), proxyLines, colCardBorder)
	s.line("")
	s.solidControls(m.focus, m.tallButtons(),
		button{"edit-proxy", m.tr("Edit", "编辑"), m.busy || p == nil || isTun, varPrimary},
		button{"proxy-on", m.tr("Enable", "启用"), m.busy || p == nil || isTun || p["enabled"] == true, varSuccess},
		button{"proxy-off", m.tr("Disable", "禁用"), m.busy || p == nil || p["enabled"] != true, varError},
		button{"refresh", m.tr("Refresh", "刷新"), m.busy, varWarning},
	)

	s.line("")
	devStr := stYellow.Render(m.tr("No", "否"))
	if t["device_available"] == true {
		devStr = stGreen.Render(m.tr("Yes", "是"))
	}
	capStr := stRed.Render(m.tr("No (sudo)", "否（需 sudo）"))
	if t["capabilities_ready"] == true {
		capStr = stGreen.Render(m.tr("Yes (root)", "是（root）"))
	}
	s.titledCard(m.tr("TUN (sudo)", "TUN（需 sudo）"), []string{
		stMain.Render("TUN: ") + m.onOff(t["enabled"] == true) +
			stMuted.Render("  |  ") + stMain.Render(m.tr("device: ", "设备: ")) + devStr +
			stMuted.Render("  |  ") + stMain.Render(m.tr("root: ", "权限: ")) + capStr,
		stMuted.Render(m.tr("Requires root and /dev/net/tun.", "需要 root 与 /dev/net/tun。")),
	}, colCardBorder)
}

func (m *model) tableHeight() int { return m.dynamicTableHeight(12) }

func rowWindow(cursor, count, size int) (int, int) {
	start := min(max(0, cursor-size+1), max(0, count-size))
	return start, min(count, start+size)
}

func (m *model) drawSubscriptions(s *surface) {
	has := len(m.data.subs) > 0
	disabled := m.busy || !has
	s.line("")
	s.solidControls(m.focus, m.tallButtons(),
		button{"add-sub", m.tr("Add", "添加"), m.busy, varPrimary},
		button{"edit-sub", m.tr("Edit", "编辑"), disabled, varPrimary},
		button{"use-sub", m.tr("Use Selected", "启用选中"), disabled, varSuccess},
		button{"refresh-sub", m.tr("Update", "更新选中"), disabled, varWarning},
		button{"refresh-all", m.tr("Update All", "更新全部"), disabled, varPrimary},
		button{"delete-sub", m.tr("Delete", "删除"), disabled, varError},
	)
	s.line("")
	if !has {
		s.card([]string{stMuted.Render(m.tr("No subscriptions. Press 'a' to add.", "暂无订阅，按 'a' 添加。"))}, colCardBorder)
		return
	}
	start, end := rowWindow(m.sub, len(m.data.subs), m.dynamicTableHeight(len(s.lines)+2))
	hdr := fmt.Sprintf("  %-4s %-22s %-20s  (%d–%d of %d)", m.tr("Act", "启用"), m.tr("Name", "名称"), m.tr("Updated", "更新时间"), start+1, end, len(m.data.subs))
	if s.width < 52 {
		hdr = fmt.Sprintf("  %s  (%d–%d of %d)", m.tr("Name", "名称"), start+1, end, len(m.data.subs))
	}
	s.rawLine(fillOpaqueBG(stBlue.Render(hdr), s.width, s.pal.bgCardSeq))
	s.line(stMuted.Render(strings.Repeat("─", s.width)))
	for i := start; i < end; i++ {
		row := m.data.subs[i]
		mark := " ○ "
		if row["active"] == true {
			mark = " ● "
		}
		var label string
		if s.width >= 52 {
			nameW := max(12, s.width-27)
			updated := formatShanghaiTime(value(row["updated_at"]))
			label = " " + mark + " " + pad(value(row["name"]), nameW) + "  " + clip(updated, 19)
		} else {
			label = " " + mark + " " + value(row["name"])
		}
		s.row(fmt.Sprintf("sub-row-%d", i), label, i == m.sub, m.focus == "sub-table", i)
	}
}

func (m *model) drawNodes(s *surface) {
	g := m.groupRow()
	groups := m.groups()
	s.line("")

	// Row 1: Inline Proxy Group selector chips (no secondary page)
	if len(groups) > 0 {
		chips := make([]inlineChip, 0, len(groups))
		for i, gr := range groups {
			gName := name(gr, "name")
			chips = append(chips, inlineChip{
				id:       fmt.Sprintf("group-chip-%d", i),
				label:    gName,
				active:   gName == m.group,
				disabled: m.busy,
				variant:  varPrimary,
			})
		}
		s.inlineChipRow(m.focus, m.tr("Groups  ", "代理组  "), chips...)
		s.line("")
	}

	// Row 2: Inline Routing Mode segmented switcher + Inline Sort cycle chip (no secondary page)
	curMode := strings.ToLower(name(m.data.nodes, "mode"))
	curSort := name(m.data.nodes, "sort_mode")
	sortLabel := m.tr("Sort: Latency ↻", "排序: 延迟 ↻")
	switch curSort {
	case "a-z":
		sortLabel = m.tr("Sort: A–Z ↻", "排序: 名称 A–Z ↻")
	case "z-a":
		sortLabel = m.tr("Sort: Z–A ↻", "排序: 名称 Z–A ↻")
	}
	noNodes := m.busy || m.data.nodes == nil
	s.inlineChipRow(m.focus, m.tr("Mode    ", "模式    "),
		inlineChip{id: "mode-rule", label: m.tr("Rule", "规则"), active: curMode == "rule", disabled: noNodes, variant: varSuccess},
		inlineChip{id: "mode-global", label: m.tr("Global", "全局"), active: curMode == "global", disabled: noNodes, variant: varWarning},
		inlineChip{id: "mode-direct", label: m.tr("Direct", "直连"), active: curMode == "direct", disabled: noNodes, variant: varInfo},
		inlineChip{id: "sort", label: sortLabel, active: false, disabled: noNodes, variant: varPrimary},
	)
	s.line("")

	// Row 3: Node action buttons
	rows := m.nodes()
	row := at(rows, m.node)
	waiting := m.data.progress.Running
	s.controls(m.focus,
		button{"refresh", m.tr("Refresh", "刷新"), m.busy, varPrimary},
		button{"use-node", m.tr("Select Node", "切换节点"), m.busy || row["selectable"] != true, varSuccess},
		button{"test-node", m.tr("Test Selected", "测速选中"), m.busy || waiting || row == nil, varWarning},
		button{"test-all", m.tr("Test All", "全部测速"), m.busy || waiting || len(groups) == 0, varPrimary},
	)
	if g == nil {
		s.line("")
		s.card([]string{stMuted.Render(m.tr("Start core with an active subscription.", "请先启用订阅并启动核心。"))}, colCardBorder)
		return
	}
	s.line("")
	modeTag := stYellow.Render(m.tr("auto", "自动"))
	if g["selectable"] == true {
		modeTag = stGreen.Render(m.tr("manual", "手动"))
	}
	s.line(" " + stMain.Render(m.tr("Group: ", "代理组: ")) + stCyan.Render(value(g["name"])) +
		stMuted.Render("  |  ") + stMain.Render(m.tr("type: ", "类型: ")) + stMain.Render(value(g["type"])) +
		stMuted.Render("  |  ") + stMain.Render(m.tr("mode: ", "方式: ")) + modeTag +
		stMuted.Render("  |  ") + stMain.Render(m.tr("active: ", "当前: ")) + stGreen.Render(value(g["now"])))
	if waiting {
		s.line(" " + stCyan.Render(fmt.Sprintf(m.tr("Testing: %d/%d  %s", "测速中: %d/%d  %s"), m.data.progress.Done, m.data.progress.Total, value(m.data.progress.Current))))
	} else if p := m.data.progress.Error; p != nil {
		s.line(" " + stRed.Render(value(p)))
	} else if result, ok := m.data.progress.Result.(map[string]any); ok {
		s.line(" " + stGreen.Render(fmt.Sprintf(m.tr("Latency test: %v ok, %v failed", "测速结果: %v 成功, %v 失败"), result["tested"], result["failed"])))
	}
	if len(rows) == 0 {
		s.line("")
		s.line(" " + stMuted.Render(m.tr("No nodes in this group.", "当前代理组暂无节点。")))
		return
	}
	s.line("")
	start, end := rowWindow(m.node, len(rows), m.dynamicTableHeight(len(s.lines)+2))
	delayW := 10
	nameW := max(6, s.width-delayW-5)
	hdr := " " + pad(fmt.Sprintf("  %s  (%d–%d of %d)", m.tr("Node", "节点"), start+1, end, len(rows)), nameW+2) + " " + pad(m.tr("Delay", "延迟"), delayW)
	s.rawLine(fillOpaqueBG(stBlue.Render(hdr), s.width, s.pal.bgCardSeq))
	s.line(stMuted.Render(strings.Repeat("─", s.width)))
	for i := start; i < end; i++ {
		r := rows[i]
		mark := "○"
		if r["selected"] == true {
			mark = "●"
		}
		leftPart := " " + mark + " " + pad(value(r["node"]), nameW)
		delayCell := formatDelayCell(r["delay"], delayW, m.isZH())
		s.row(fmt.Sprintf("node-row-%d", i), leftPart+" "+delayCell, i == m.node, m.focus == "node-table", i)
	}
}

func (m *model) drawRules(s *surface) {
	kind := m.currentRuleKind()
	entries := m.currentRules()
	has := len(entries) > 0
	s.line("")

	s.inlineChipRow(m.focus, m.tr("List    ", "清单    "),
		inlineChip{id: "rule-direct", label: m.tr("DIRECT (direct.txt)", "直连 (direct.txt)"), active: kind == "direct", disabled: m.busy, variant: varSuccess},
		inlineChip{id: "rule-proxy", label: m.tr("PROXY (proxy.txt)", "代理 (proxy.txt)"), active: kind == "proxy", disabled: m.busy, variant: varPrimary},
	)
	s.line("")
	s.controls(m.focus,
		button{"add-rule", m.tr("Add", "添加"), m.busy, varPrimary},
		button{"del-rule", m.tr("Delete", "删除"), m.busy || !has, varError},
		button{"preset-cn", m.tr("LAN+CN", "内网+国内"), m.busy, varSuccess},
		button{"preset-ai", m.tr("AI Proxy", "AI 代理"), m.busy, varWarning},
		button{"reload-rules", m.tr("Reload", "重载"), m.busy, varPrimary},
	)
	s.line("")
	hint := m.tr(
		"Synced to Fake-IP & NO_PROXY: domain, =exact, ~keyword, CIDR, @geosite:cn, @geoip:cn",
		"同步 Fake-IP 与 NO_PROXY：域名、=精确、~关键词、CIDR、@geosite:cn、@geoip:cn",
	)
	if kind == "proxy" {
		hint = m.tr(
			"Routed via proxy ahead of subscription rules (e.g. openai.com, chatgpt.com)",
			"优先走代理组（如 openai.com、chatgpt.com）",
		)
	}
	s.line(" " + stMuted.Render(hint))
	if !has {
		s.line("")
		s.card([]string{stMuted.Render(m.tr("No entries in "+kind+".txt.", kind+".txt 暂无规则。"))}, colCardBorder)
		return
	}
	s.line("")
	start, end := rowWindow(m.ruleIdx, len(entries), m.dynamicTableHeight(len(s.lines)+2))
	hdr := fmt.Sprintf(m.tr("  %s.txt entries (%d–%d of %d)", "  %s.txt 规则列表 (%d–%d / %d)"), kind, start+1, end, len(entries))
	s.rawLine(fillOpaqueBG(stBlue.Render(hdr), s.width, s.pal.bgCardSeq))
	s.line(stMuted.Render(strings.Repeat("─", s.width)))
	for i := start; i < end; i++ {
		prefix := " DIRECT  "
		if kind == "proxy" {
			prefix = " PROXY   "
		}
		s.row(fmt.Sprintf("rule-row-%d", i), prefix+entries[i], i == m.ruleIdx, m.focus == "rule-table", i)
	}
}

func (m *model) drawDialog(s *surface) {
	d := m.dialog
	s.line("")
	s.line(lipgloss.NewStyle().Background(colPrimaryBG).Foreground(colTextBright).Bold(true).Width(s.width).Render(clip("  "+d.title, s.width)))
	if d.question != "" {
		s.line("  " + stMain.Render(safe(d.question)))
	}
	for i, opt := range d.options {
		focused := m.focus == optionID(i)
		s.row(optionID(i), "  "+safe(opt.label), focused, focused, i)
	}
	for i := range d.fields {
		f := &d.fields[i]
		s.line("  " + stTitle.Render(f.label))
		focused := m.focus == fieldID(i)
		s.row(fieldID(i), "  "+fieldView(f, max(4, s.width-4), focused), focused, focused, i)
	}
	if d.problem != "" {
		s.line("  " + stRed.Render("❌ "+safe(d.problem)))
	}
	buttons := []button{{"cancel", m.tr("Cancel", "取消"), m.busy, varError}}
	if d.save != nil {
		buttons = append(buttons, button{"submit", d.submit, m.busy, varSuccess})
	}
	s.controls(m.focus, buttons...)
}

func fieldView(f *field, width int, focused bool) string {
	display := func(runes []rune) string {
		if f.masked {
			return strings.Repeat("•", len(runes))
		}
		return safe(string(runes))
	}
	before, after := display(f.text[:f.pos]), display(f.text[f.pos:])
	if !focused {
		return clip(before+after, width)
	}
	left := max(0, ansi.StringWidth(before)-max(0, width-2))
	before = ansi.TruncateLeft(before, left, "")
	return before + "▏" + clip(after, width-ansi.StringWidth(before)-1)
}

type frame struct {
	head, body, foot surface
	scroll, height   int
}

func (m *model) frame() frame {
	width := max(1, m.width)
	pal := paletteFor(m.profile)
	f := frame{head: m.header(width), body: m.body(width), foot: surface{width: width, pal: pal}}
	text := m.status
	failed := m.failed
	if text == "" && m.data.err != nil {
		text, failed = m.data.err.Error(), true
	}
	if text == "" {
		text = m.tr("Ready", "就绪")
	}
	f.foot.rawLine(formatStatusBar(pal, text, failed, width, m.isZH()))

	help := m.tr(
		"1-5 Tabs · Tab Focus · Enter Activate · L en/文 · r Refresh · s Start · x Stop · q Quit",
		"1-5 切页 · Tab 焦点 · Enter 确认 · L 中/英 · r 刷新 · s 启动 · x 停止 · q 退出",
	)
	if m.dialog != nil {
		help = m.tr("Tab Focus · Enter Confirm · Esc Cancel", "Tab 焦点 · Enter 确认 · Esc 取消")
	} else if width < 82 {
		help = m.tr("1-5 · Tab · Enter · L en/文 · q Quit", "1-5 · Tab · Enter · L 中/英 · q 退出")
	}
	if m.busy {
		help = m.tr("Operation in progress…", "正在执行操作…")
	}
	credit := "by XLY23333"
	if width >= ansi.StringWidth(help)+ansi.StringWidth(credit)+4 {
		gap := width - ansi.StringWidth(help) - ansi.StringWidth(credit) - 2
		f.foot.line(" " + stMuted.Render(help) + strings.Repeat(" ", gap) + stMuted.Render(credit) + " ")
	} else {
		f.foot.line(" " + stMuted.Render(help))
	}

	f.height = max(1, m.height-len(f.head.lines)-len(f.foot.lines))
	f.scroll = min(max(0, m.scroll), max(0, len(f.body.lines)-f.height))
	return f
}

func (m *model) View() tea.View {
	if m.width < 25 || m.height < 9 {
		v := tea.NewView(clip("Enlarge terminal · q Quit", m.width))
		v.AltScreen = true
		return v
	}
	pal := paletteFor(m.profile)
	f := m.frame()
	end := min(len(f.body.lines), f.scroll+f.height)
	lines := append([]string{}, f.head.lines...)
	lines = append(lines, f.body.lines[f.scroll:end]...)
	for len(lines) < len(f.head.lines)+f.height {
		lines = append(lines, fillOpaqueBG("", m.width, pal.bgScreenSeq))
	}
	lines = append(lines, f.foot.lines...)
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	// Do NOT set v.BackgroundColor (OSC 11): terminals with background_image or opacity
	// (e.g. kitty) render the default background color as transparent, leaking wallpaper.
	return v
}

func focusID(id string) string {
	if strings.HasPrefix(id, "sub-row-") {
		return "sub-table"
	}
	if strings.HasPrefix(id, "node-row-") {
		return "node-table"
	}
	if strings.HasPrefix(id, "rule-row-") {
		return "rule-table"
	}
	return id
}

func (m *model) moveFocus(delta int) {
	f := m.frame()
	var ids []string
	if m.dialog == nil {
		ids = append(ids, fmt.Sprintf("tab-%d", m.page))
	}
	for _, h := range f.body.hits {
		id := focusID(h.id)
		if !h.disabled && (len(ids) == 0 || ids[len(ids)-1] != id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	index := -1
	for i, id := range ids {
		if id == m.focus {
			index = i
			break
		}
	}
	if index == -1 && delta < 0 {
		index = 0
	}
	if delta < 0 {
		delta = -1
	} else {
		delta = 1
	}
	m.focus = ids[(index+delta+len(ids))%len(ids)]
	m.revealFocus()
}

func (m *model) revealFocus() {
	f := m.frame()
	m.scroll = f.scroll
	if strings.HasPrefix(m.focus, "tab-") {
		m.scroll = 0
		return
	}
	target := m.focus
	if target == "sub-table" {
		target = fmt.Sprintf("sub-row-%d", m.sub)
	} else if target == "node-table" {
		target = fmt.Sprintf("node-row-%d", m.node)
	} else if target == "rule-table" {
		target = fmt.Sprintf("rule-row-%d", m.ruleIdx)
	}
	for _, h := range f.body.hits {
		if h.id == target {
			m.scroll = min(m.scroll, h.row)
			m.scroll = max(m.scroll, h.bottom-f.height+1)
			return
		}
	}
}

func hitAt(hits []hit, x, y int) (hit, bool) {
	for _, h := range hits {
		bottom := h.bottom
		if bottom < h.row {
			bottom = h.row
		}
		if y >= h.row && y <= bottom && x >= h.left && x < h.end {
			return h, true
		}
	}
	return hit{}, false
}

func (m *model) click(x, y int) tea.Cmd {
	if m.width < 25 || m.height < 9 {
		return nil
	}
	f := m.frame()
	heading := len(f.head.lines)
	if y < heading {
		if h, ok := hitAt(f.head.hits, x, y); ok && m.dialog == nil {
			p, _ := strconv.Atoi(strings.TrimPrefix(h.id, "tab-"))
			m.setPage(page(p))
		}
		return nil
	}
	if y >= heading+f.height || m.busy {
		return nil
	}
	h, ok := hitAt(f.body.hits, x, y-heading+f.scroll)
	if !ok || h.disabled {
		return nil
	}
	id := h.id
	m.focus = focusID(id)
	switch m.focus {
	case "sub-table":
		m.sub, _ = strconv.Atoi(strings.TrimPrefix(id, "sub-row-"))
	case "node-table":
		m.node, _ = strconv.Atoi(strings.TrimPrefix(id, "node-row-"))
	case "rule-table":
		m.ruleIdx, _ = strconv.Atoi(strings.TrimPrefix(id, "rule-row-"))
	default:
		if m.activeField() == nil {
			return m.activate(id)
		}
	}
	return nil
}

func (m *model) wheel(x, y, delta int) {
	f := m.frame()
	heading := len(f.head.lines)
	if y < heading || y >= heading+f.height {
		return
	}
	if h, ok := hitAt(f.body.hits, x, y-heading+f.scroll); ok && m.dialog == nil {
		if id := focusID(h.id); id == "sub-table" || id == "node-table" || id == "rule-table" {
			m.moveRow(delta, "")
			return
		}
	}
	m.scroll = min(max(0, f.scroll+delta), max(0, len(f.body.lines)-f.height))
}
