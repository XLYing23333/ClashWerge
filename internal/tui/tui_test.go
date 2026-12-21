package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/XLYing23333/ClashWerge/internal/app"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func key(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Text: text}
}

func clickControl(t *testing.T, m *model, id string) tea.Cmd {
	t.Helper()
	f := m.frame()
	for _, h := range f.head.hits {
		if h.id == id {
			_, cmd := m.Update(tea.MouseClickMsg{X: h.left, Y: h.row, Button: tea.MouseLeft})
			return cmd
		}
	}
	for _, h := range f.body.hits {
		if h.id == id && h.row >= f.scroll && h.row < f.scroll+f.height {
			_, cmd := m.Update(tea.MouseClickMsg{X: h.left, Y: h.row - f.scroll + len(f.head.lines), Button: tea.MouseLeft})
			return cmd
		}
	}
	t.Fatalf("control %q is not visible", id)
	return nil
}

func TestSubscriptionDialogAcceptsPasteWithoutRenderingURL(t *testing.T) {
	m := &model{width: 80, height: 24, focus: "tab-0"}
	clickControl(t, m, "tab-2")
	clickControl(t, m, "add-sub")
	m.Update(tea.PasteMsg{Content: "示例订阅"})
	m.Update(key(tea.KeyTab, ""))
	const url = "https://example.com/subscription?token=fixture"
	m.Update(tea.PasteMsg{Content: url})
	m.Update(key(tea.KeyLeft, ""))
	m.Update(key(tea.KeyBackspace, ""))
	m.Update(key('r', "r"))
	if field := m.activeField(); field == nil || string(field.text) != url {
		t.Fatalf("pasted URL was not edited in place: %+v", field)
	}
	view := m.View()
	if strings.Contains(view.Content, url) || !strings.Contains(view.Content, "示例订阅") || !strings.Contains(view.Content, "•••") {
		t.Fatal("form did not render the subscription name and masked input")
	}
	if !view.AltScreen || view.MouseMode != tea.MouseModeCellMotion {
		t.Fatal("terminal mouse or alternate screen is unavailable")
	}
	if cmd := m.key(key(tea.KeyEnter, "")); cmd == nil || !m.busy {
		t.Fatal("Enter did not submit the form")
	}
	m.Update(actionMsg{label: "Save subscription", err: errors.New("Download failed")})
	if m.dialog == nil || m.dialog.problem != "Download failed" || string(m.activeField().text) != url {
		t.Fatal("failed submission did not retain the entered value")
	}
	m.Update(key(tea.KeyEsc, ""))
	if m.dialog != nil || m.focus != "add-sub" {
		t.Fatal("Esc did not restore focus to the form opener")
	}
}

func TestNodesKeepSelectionAcrossRefreshAndResize(t *testing.T) {
	m := &model{width: 80, height: 24, focus: "tab-0"}
	one := map[string]any{"node": "节点一", "selectable": true, "delay": 35}
	two := map[string]any{"node": "节点二", "selectable": true}
	third := map[string]any{"node": "node-three", "selectable": true}

	makeSnapshot := func(rows ...map[string]any) snapshotMsg {
		return snapshotMsg{nodes: map[string]any{
			"active_group": "Group", "mode": "rule", "sort_mode": "latency",
			"groups": []map[string]any{{"name": "Group", "nodes": rows}},
		}}
	}
	m.Update(makeSnapshot(one, two, third))
	clickControl(t, m, "tab-3")
	m.Update(key(tea.KeyDown, ""))
	if m.focus != "node-table" || m.node != 0 {
		t.Fatal("Down should enter the table on the current row")
	}
	m.Update(key(tea.KeyDown, ""))
	if m.node != 1 {
		t.Fatal("Down should move within the focused table")
	}
	m.Update(makeSnapshot(third, one, two))
	if name(at(m.nodes(), m.node), "node") != "节点二" {
		t.Fatal("refresh changed the selected node")
	}
	m.Update(tea.WindowSizeMsg{Width: 28, Height: 10})
	f := m.frame()
	if f.scroll == 0 {
		t.Fatal("resize did not scroll the focused row into view")
	}
	assertVisible(t, m, "节点二")
	clickControl(t, m, "node-row-2")
	if m.focus != "node-table" || m.node != 2 {
		t.Fatal("mouse and viewport disagree about the selected row")
	}
	m.Update(key('g', "g"))
	if m.dialog != nil {
		t.Fatal("Nodes group switching must stay inline without opening a secondary dialog page")
	}
	assertVisible(t, m, "节点二")
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertVisible(t, m, "Group")
}

func TestResponsiveTrafficChartAndInlineNodesControls(t *testing.T) {
	m := &model{width: 160, height: 48, focus: "tab-0", lang: "zh"}
	m.data.dashboard = map[string]any{"active": true, "mode": "rule", "network_mode": "system", "proxy_host": "127.0.0.1", "proxy_port": 7897}
	m.rx = []int{0, 120000, 560000, 1800000, 920000}
	m.tx = []int{0, 15000, 82000, 45000, 21000}

	// Tall terminal should render multi-row responsive traffic graph with peak & 0 B/s axis labels
	tallView := m.View().Content
	if !strings.Contains(tallView, "实时流量") || !strings.Contains(tallView, "peak") || !strings.Contains(tallView, "0 B/s") {
		t.Fatal("tall dashboard did not render multi-row responsive traffic panel")
	}
	assertVisible(t, m, "启动")

	// Compact terminal (80x24) should shrink cleanly without overflowing width or height
	m.width, m.height = 80, 24
	assertVisible(t, m, "实时流量")
	assertVisible(t, m, "启动")

	// Nodes tab: inline group chips, mode chips, and sort cycle must not open a secondary dialog
	m.width, m.height = 120, 36
	m.data.nodes = map[string]any{
		"active_group": "吹雪云", "mode": "rule", "sort_mode": "latency",
		"groups": []map[string]any{
			{"name": "GLOBAL", "type": "Selector", "selectable": true, "now": "SG-01", "nodes": []map[string]any{{"node": "SG-01", "selectable": true, "delay": 42}}},
			{"name": "吹雪云", "type": "Selector", "selectable": true, "now": "SG-02", "nodes": []map[string]any{{"node": "SG-02", "selectable": true, "selected": true, "delay": 68}}},
		},
	}
	m.group = "吹雪云"
	clickControl(t, m, "tab-3")
	assertVisible(t, m, "吹雪云")
	assertVisible(t, m, "GLOBAL")
	assertVisible(t, m, "规则")
	assertVisible(t, m, "延迟")
	for _, h := range m.frame().body.hits {
		if h.id == "group" {
			t.Fatal("legacy secondary-page group dropdown button should be replaced by inline group-chip-* controls")
		}
	}
	if m.dialog != nil {
		t.Fatal("unexpected dialog opened on Nodes tab")
	}
}

func TestCommonConnectivityTwoColumnCard(t *testing.T) {
	m := &model{width: 120, height: 36, focus: "tab-0", lang: "zh"}
	m.data.dashboard = map[string]any{"active": true, "mode": "rule", "network_mode": "system", "proxy_host": "127.0.0.1", "proxy_port": 7897}
	m.aiProbes = []app.AIProbe{
		{Name: "OpenAI", OK: true, StatusCode: 401, LatencyMs: 520},
		{Name: "Codex", OK: true, StatusCode: 405, LatencyMs: 339},
		{Name: "Anthropic", OK: true, StatusCode: 405, LatencyMs: 306},
		{Name: "Antigravity", OK: true, StatusCode: 200, LatencyMs: 280},
		{Name: "GitHub", OK: true, StatusCode: 403, LatencyMs: 303},
		{Name: "YouTube", OK: true, StatusCode: 204, LatencyMs: 215},
	}
	content := m.View().Content
	assertVisible(t, m, "常用连通性诊断")
	for _, want := range []string{"OpenAI", "Codex", "Anthropic", "Antigravity", "GitHub", "YouTube"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing probe %q in dashboard connectivity card", want)
		}
	}
	// Verify 2-column pairing on the same lines
	for _, line := range strings.Split(content, "\n") {
		if strings.Contains(line, "OpenAI") && !strings.Contains(line, "Antigravity") {
			t.Fatalf("expected OpenAI and Antigravity on same row: %q", ansi.Strip(line))
		}
		if strings.Contains(line, "Codex") && !strings.Contains(line, "GitHub") {
			t.Fatalf("expected Codex and GitHub on same row: %q", ansi.Strip(line))
		}
		if strings.Contains(line, "Anthropic") && !strings.Contains(line, "YouTube") {
			t.Fatalf("expected Anthropic and YouTube on same row: %q", ansi.Strip(line))
		}
	}
}

func TestCrossPlatformColorPalettes(t *testing.T) {
	tc := paletteFor(colorprofile.TrueColor)
	if !strings.HasPrefix(tc.bgScreenSeq, "\x1b[48;2;") {
		t.Fatalf("TrueColor palette must emit RGB background: %+v", tc)
	}
	a256 := paletteFor(colorprofile.ANSI256)
	if a256.bgScreenSeq != "\x1b[48;5;235m" || a256.bgCardSeq != "\x1b[48;5;234m" {
		t.Fatalf("ANSI256 palette must use explicit neutral grays 235/234: %+v", a256)
	}
	a16 := paletteFor(colorprofile.ANSI)
	if a16.bgScreenSeq != "" || a16.screenBG != nil {
		t.Fatalf("ANSI16 palette must use terminal native background: %+v", a16)
	}
	m := &model{width: 100, height: 30, focus: "tab-0"}
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	v := m.View()
	if v.BackgroundColor != nil {
		t.Fatal("View.BackgroundColor must stay nil so wallpaper/opacity terminals stay opaque")
	}
	if !strings.Contains(v.Content, "\x1b[48;2;40;44;52m") {
		t.Fatal("TrueColor View must emit explicit opaque screen background sequences")
	}
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI256})
	if !strings.Contains(m.View().Content, "\x1b[48;5;235m") {
		t.Fatal("ANSI256 View must emit explicit neutral gray 235 background sequences")
	}
}

func assertVisible(t *testing.T, m *model, name string) {
	t.Helper()
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != m.height {
		t.Fatalf("view has %d lines, want %d", len(lines), m.height)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > m.width {
			t.Fatalf("line overflows terminal width: %q", ansi.Strip(line))
		}
	}
	if !strings.Contains(strings.Join(lines, "\n"), name) {
		t.Fatalf("%q is outside the viewport", name)
	}
}

func TestDeleteSubscriptionRequiresConfirmation(t *testing.T) {
	m := &model{width: 80, height: 24, focus: "tab-2", page: subscriptions}
	m.data.subs = []map[string]any{{"name": "Example"}}
	if cmd := clickControl(t, m, "delete-sub"); cmd != nil || m.dialog == nil || m.busy {
		t.Fatal("deletion must wait for confirmation")
	}
	if cmd := m.key(key(tea.KeyEnter, "")); cmd != nil || m.dialog != nil {
		t.Fatal("Enter on the default Cancel control must cancel deletion")
	}
}

func TestRulesTabAndThreeRowButtonsHitTest(t *testing.T) {
	m := &model{width: 100, height: 30, focus: "tab-0", ruleKind: "direct"}
	m.data.dashboard = map[string]any{"active": false, "mode": "rule", "network_mode": "system", "proxy_host": "127.0.0.1", "proxy_port": 7897}
	m.data.directEntries = []string{"10.0.0.0/8", "@geosite:cn"}
	m.data.proxyEntries = []string{"openai.com", "chatgpt.com"}

	// Verify 3-row solid Start button renders with height == 3 on normal terminal
	f := m.frame()
	foundStart := false
	for _, h := range f.body.hits {
		if h.id == "start" {
			foundStart = true
			if h.bottom-h.row != 2 {
				t.Fatalf("expected 3-row solid button for Start, got row=%d bottom=%d", h.row, h.bottom)
			}
		}
	}
	if !foundStart {
		t.Fatal("Start button not found on Dashboard")
	}

	// Switch to Rules tab (5th tab) and toggle between DIRECT and PROXY lists
	clickControl(t, m, "tab-4")
	if m.page != rulesPage {
		t.Fatalf("expected rulesPage, got %v", m.page)
	}
	assertVisible(t, m, "@geosite:cn")
	// Toggle language via en/文 button
	clickControl(t, m, "tab-0")
	clickControl(t, m, "toggle-lang")
	if !m.isZH() {
		t.Fatal("toggle-lang did not switch to zh")
	}
	assertVisible(t, m, "仪表盘")
	assertVisible(t, m, "启动")
	clickControl(t, m, "toggle-lang")
	if m.isZH() {
		t.Fatal("second toggle-lang did not switch back to en")
	}
	assertVisible(t, m, "Dashboard")
}
