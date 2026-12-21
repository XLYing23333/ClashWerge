package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/XLYing23333/ClashWerge/internal/app"
	"github.com/XLYing23333/ClashWerge/internal/tui"
)

func printJSON(v any) { b, _ := json.MarshalIndent(v, "", "  "); fmt.Println(string(b)) }
func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "ClashWerge:", e)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		help()
		return nil
	}
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("ClashWerge", app.Version, "Mihomo")
		return nil
	}
	global := flag.NewFlagSet("clashwerge", flag.ContinueOnError)
	home := global.String("home", "", "data root (default: caller's ~/.clashwerge)")
	uid := global.String("owner-uid", "", "account UID for systemd (root only)")
	if e := global.Parse(args); e != nil {
		return e
	}
	args = global.Args()
	if len(args) > 0 && (args[0] == "version" || args[0] == "--version") {
		fmt.Println("ClashWerge", app.Version, "Mihomo")
		return nil
	}
	if len(args) > 0 && (args[0] == "help" || args[0] == "--help") {
		help()
		return nil
	}
	owner, e := app.ResolveOwner(*uid)
	if e != nil {
		return e
	}
	store, e := app.NewStore(owner, *home)
	if e != nil {
		return e
	}
	a := app.New(store)
	if len(args) == 0 {
		return tui.Run(a)
	}
	switch args[0] {
	case "start", "stop", "restart":
		if len(args) != 1 {
			return errors.New("unexpected arguments")
		}
		if e = a.Service(args[0]); e == nil {
			fmt.Printf("ClashWerge core %s completed.\n", args[0])
			if args[0] != "stop" && exists(filepath.Join(store.Paths.Config, "proxy.env")) {
				fmt.Println("Load Shell proxy: source", filepath.Join(store.Paths.Config, "proxy.env"))
			}
		}
		return e
	case "daemon":
		return a.Daemon()
	case "status":
		printJSON(a.Status())
		return nil
	case "direct":
		if len(args) < 2 {
			return errors.New("usage: clashwerge direct init|check|reload|add ENTRY|remove ENTRY|preset lan|cn")
		}
		switch args[1] {
		case "init":
			if e = a.InitDirect(); e == nil {
				fmt.Println(a.DirectPath())
			}
			return e
		case "check":
			rules, e := a.CheckDirect()
			if e == nil {
				printJSON(map[string]any{"path": a.DirectPath(), "rules": rules, "no_proxy": a.DirectNoProxyEntries()})
			}
			return e
		case "reload":
			return a.ReloadDirect()
		case "add":
			if len(args) != 3 {
				return errors.New("usage: clashwerge direct add ENTRY")
			}
			return a.AddDirectEntry(args[2])
		case "remove":
			if len(args) != 3 {
				return errors.New("usage: clashwerge direct remove ENTRY")
			}
			return a.RemoveDirectEntry(args[2])
		case "preset":
			if len(args) != 3 {
				return errors.New("usage: clashwerge direct preset lan|cn")
			}
			items, e := a.ApplyDirectPreset(args[2])
			if e == nil {
				printJSON(map[string]any{"path": a.DirectPath(), "preset": args[2], "added": items})
			}
			return e
		}
		return errors.New("usage: clashwerge direct init|check|reload|add ENTRY|remove ENTRY|preset lan|cn")
	case "proxy":
		if len(args) < 2 {
			return errors.New("usage: clashwerge proxy init|check|reload|add ENTRY|remove ENTRY|preset ai")
		}
		switch args[1] {
		case "init":
			if e = a.InitProxyList(); e == nil {
				fmt.Println(a.ProxyListPath())
			}
			return e
		case "check":
			rules, e := a.CheckProxyList()
			if e == nil {
				printJSON(map[string]any{"path": a.ProxyListPath(), "rules": rules})
			}
			return e
		case "reload":
			return a.ReloadDirect()
		case "add":
			if len(args) != 3 {
				return errors.New("usage: clashwerge proxy add ENTRY")
			}
			return a.AddProxyEntry(args[2])
		case "remove":
			if len(args) != 3 {
				return errors.New("usage: clashwerge proxy remove ENTRY")
			}
			return a.RemoveProxyEntry(args[2])
		case "preset":
			if len(args) != 3 {
				return errors.New("usage: clashwerge proxy preset ai")
			}
			items, e := a.ApplyProxyPreset(args[2])
			if e == nil {
				printJSON(map[string]any{"path": a.ProxyListPath(), "preset": args[2], "added": items})
			}
			return e
		}
		return errors.New("usage: clashwerge proxy init|check|reload|add ENTRY|remove ENTRY|preset ai")
	case "check-ai":
		probes, e := a.CheckAI()
		if e == nil {
			printJSON(probes)
		}
		return e
	case "init":
		f := flag.NewFlagSet("clashwerge init", flag.ContinueOnError)
		uninstall := f.Bool("uninstall", false, "remove ClashWerge user-level symlink and shell rc blocks")
		noRC := f.Bool("no-rc", false, "skip editing ~/.bashrc, ~/.zshrc, and ~/.zshenv")
		asJSON := f.Bool("json", false, "print JSON output")
		if e = f.Parse(args[1:]); e != nil {
			return e
		}
		if f.NArg() != 0 {
			return errors.New("unexpected init arguments")
		}
		if *uninstall {
			res, err := a.UninstallUser()
			if err != nil {
				return err
			}
			if *asJSON {
				printJSON(res)
				return nil
			}
			if res.Symlink != "" {
				fmt.Println("Removed command symlink:", res.Symlink)
			}
			if res.AliasSymlink != "" {
				fmt.Println("Removed alias symlink:", res.AliasSymlink)
			}
			for _, rc := range res.RemovedRC {
				fmt.Println("Cleaned shell config:", rc)
			}
			fmt.Println("ClashWerge user-mode shell integration removed.")
			return nil
		}
		exe, _ := os.Executable()
		res, err := a.InitUser(exe, *noRC)
		if err != nil {
			return err
		}
		if *asJSON {
			printJSON(res)
			return nil
		}
		fmt.Println("ClashWerge user-mode initialization complete:")
		if res.Symlink != "" {
			fmt.Printf("  Command : %s -> %s\n", res.Symlink, res.Executable)
		}
		if res.AliasSymlink != "" {
			fmt.Printf("  Alias   : %s -> %s\n", res.AliasSymlink, res.Executable)
		}
		if len(res.DirectAdded) > 0 {
			fmt.Printf("  DIRECT  : applied default LAN+CN preset (+%d rules)\n", len(res.DirectAdded))
		}
		if len(res.ProxyAdded) > 0 {
			fmt.Printf("  PROXY   : applied default AI preset (+%d rules)\n", len(res.ProxyAdded))
		}
		for _, rc := range res.UpdatedRC {
			fmt.Printf("  Shell   : updated %s\n", rc)
		}
		if res.ReloadHint != "" {
			fmt.Printf("\nReload your current shell now:\n  %s\nThen launch the TUI:\n  clashwerge\n", res.ReloadHint)
		}
		return nil
	case "shell-init":
		f := flag.NewFlagSet("clashwerge shell-init", flag.ContinueOnError)
		install := f.Bool("install", false, "write integration blocks into shell rc files and symlink ~/.local/bin/clashwerge")
		uninstall := f.Bool("uninstall", false, "remove integration blocks and symlink")
		if e = f.Parse(args[1:]); e != nil {
			return e
		}
		if *uninstall {
			res, err := a.UninstallUser()
			if err == nil {
				printJSON(res)
			}
			return err
		}
		exe, _ := os.Executable()
		if *install {
			res, err := a.InitUser(exe, false)
			if err == nil {
				printJSON(res)
			}
			return err
		}
		fmt.Println(a.ShellInitSnippet(filepath.Dir(exe)))
		return nil
	case "core":
		if len(args) != 2 {
			return errors.New("usage: clashwerge core check-update|update")
		}
		switch args[1] {
		case "check-update":
			info, e := a.CheckCoreUpdate()
			if e == nil {
				printJSON(info)
			}
			return e
		case "update":
			e := a.UpdateCore()
			printJSON(a.CoreUpdateStatus())
			return e
		}
		return errors.New("usage: clashwerge core check-update|update")
	case "mode":
		if len(args) != 2 {
			return errors.New("usage: clashwerge mode system|tun")
		}
		return a.SetNetwork(args[1])
	case "logs":
		if len(args) != 2 || args[1] != "clean" {
			return errors.New("usage: clashwerge logs clean")
		}
		n, count, e := a.CleanLogs()
		if e == nil {
			fmt.Printf("Cleared %d bytes and %d backups.\n", n, count)
		}
		return e
	case "source":
		if len(args) != 1 {
			return errors.New("usage: clashwerge source")
		}
		fmt.Println("source " + shellQuote(filepath.Join(store.Paths.Config, "proxy.env")))
		return nil
	case "doctor":
		printJSON(map[string]any{"version": app.Version, "owner": owner.Name, "uid": owner.UID, "home": store.Paths.Home, "config": store.Paths.Config, "core": a.CorePath(), "core_version": a.CoreVersion(), "systemd": a.HasSystemd(), "network": a.Network(), "status": a.Status()})
		return nil
	case "autostart":
		if len(args) != 2 {
			return errors.New("usage: clashwerge autostart enable|disable|status")
		}
		if args[1] == "status" {
			printJSON(a.Status())
			return nil
		}
		return a.Autostart(args[1])
	case "migrate":
		f := flag.NewFlagSet("clashwerge migrate", flag.ContinueOnError)
		from := f.String("from", "", "legacy .runtime directory")
		if e = f.Parse(args[1:]); e != nil {
			return e
		}
		if *from == "" {
			return errors.New("usage: clashwerge migrate --from /path/to/.runtime")
		}
		return a.Migrate(*from)
	case "subscriptions":
		if len(args) < 2 {
			return errors.New("usage: clashwerge subscriptions list|add NAME URL|activate NAME|refresh NAME|refresh-all|delete NAME")
		}
		switch args[1] {
		case "list":
			v, e := a.Subscriptions()
			if e == nil {
				printJSON(v)
			}
			return e
		case "add":
			if len(args) != 4 {
				return errors.New("usage: clashwerge subscriptions add NAME URL")
			}
			return a.SaveSubscription(args[2], args[3])
		case "activate", "refresh", "delete":
			if len(args) != 3 {
				return errors.New("subscription name required")
			}
			switch args[1] {
			case "activate":
				return a.Activate(args[2])
			case "refresh":
				return a.RefreshSubscription(args[2])
			default:
				return a.DeleteSubscription(args[2])
			}
		case "refresh-all":
			printJSON(a.RefreshAll())
			return nil
		}
	case "nodes":
		if len(args) == 1 || args[1] == "list" {
			v, e := a.Nodes()
			if e == nil {
				printJSON(v)
			}
			return e
		}
		switch args[1] {
		case "select":
			if len(args) != 4 {
				return errors.New("usage: clashwerge nodes select GROUP NODE")
			}
			v, e := a.SelectNode(args[2], args[3])
			if e == nil {
				printJSON(v)
			}
			return e
		case "test":
			if len(args) != 3 {
				return errors.New("usage: clashwerge nodes test NODE")
			}
			v, e := a.Delay(args[2], true)
			if e == nil {
				printJSON(v)
			}
			return e
		case "test-all":
			v, e := a.TestAll()
			if e == nil {
				printJSON(v)
			}
			return e
		}
	}
	return fmt.Errorf("unknown command: %s; run clashwerge help", args[0])
}
func exists(path string) bool    { _, e := os.Stat(path); return e == nil }
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
func help() {
	fmt.Printf(`ClashWerge %s — Mihomo (User-Mode Portable Ready)
Usage: clashwerge [--home PATH] [command]
No command opens the TUI (no sudo required for daily system-proxy mode).
  init [--uninstall] [--no-rc]       Setup ~/.local/bin/clashwerge, bashrc/zshrc/zshenv & default rules
  start | stop | restart | status      Core lifecycle (user-mode by default)
  mode system|tun                    Network mode (tun requires sudo)
  subscriptions list|add NAME URL|activate NAME|refresh NAME|refresh-all|delete NAME
  nodes list|select GROUP NODE|test NODE|test-all
  direct init|check|reload|add ENTRY|remove ENTRY|preset lan|cn
  proxy  init|check|reload|add ENTRY|remove ENTRY|preset ai
  check-ai                           Probe OpenAI / Codex / Anthropic / GitHub via proxy
  shell-init [--install|--uninstall] Print or install Bash/Zsh integration snippet (PATH + proxy.env)
  source                             Shell proxy loading command
  autostart enable|disable|status    System systemd autostart (requires sudo)
  logs clean                         Clear bounded core logs
  core check-update|update           Check or update Mihomo
  doctor | version | help
  migrate --from /path/to/.runtime
Data defaults to ~/.clashwerge (no global install or sudo required for portable user mode).
`, app.Version)
}
