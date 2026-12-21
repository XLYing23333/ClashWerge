package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	rcBlockStart  = "# >>> ClashWerge >>>"
	rcBlockEnd    = "# <<< ClashWerge <<<"
	envBlockStart = "# >>> ClashWerge proxy env >>>"
	envBlockEnd   = "# <<< ClashWerge proxy env <<<"
)

type InitResult struct {
	Executable   string   `json:"executable"`
	Symlink      string   `json:"symlink,omitempty"`
	AliasSymlink string   `json:"alias_symlink,omitempty"`
	DirectAdded  []string `json:"direct_added,omitempty"`
	ProxyAdded   []string `json:"proxy_added,omitempty"`
	UpdatedRC    []string `json:"updated_rc,omitempty"`
	RemovedRC    []string `json:"removed_rc,omitempty"`
	ReloadHint   string   `json:"reload_hint,omitempty"`
}

func (a *App) ShellInitSnippet(binDir string) string {
	envPath := filepath.Join(a.Store.Paths.Config, "proxy.env")
	localBin := filepath.Join(a.Store.Owner.Home, ".local", "bin")
	pathLine := fmt.Sprintf(`case ":$PATH:" in *:%s:*) ;; *) export PATH=%s:"$PATH" ;; esac`, localBin, quoteShell(localBin))
	if binDir != "" && binDir != localBin {
		pathLine += "\n" + fmt.Sprintf(`case ":$PATH:" in *:%s:*) ;; *) export PATH=%s:"$PATH" ;; esac`, binDir, quoteShell(binDir))
	}
	return fmt.Sprintf(`# ClashWerge user-mode shell integration (Bash / Zsh)
%s
clashwerge-on() {
  if [ -f %s ]; then
    . %s
    echo "ClashWerge proxy enabled ($https_proxy)"
  else
    echo "proxy.env not found; run: clashwerge start" >&2
    return 1
  fi
}
clashwerge-off() {
  unset http_proxy https_proxy all_proxy HTTP_PROXY HTTPS_PROXY ALL_PROXY no_proxy NO_PROXY
  echo "ClashWerge proxy disabled in current shell"
}
if [ -f %s ]; then
  . %s
fi`, pathLine, quoteShell(envPath), quoteShell(envPath), quoteShell(envPath), quoteShell(envPath))
}

func (a *App) envLoadSnippet() string {
	envPath := filepath.Join(a.Store.Paths.Config, "proxy.env")
	return fmt.Sprintf(`if [ -f %s ]; then
  . %s
fi`, quoteShell(envPath), quoteShell(envPath))
}

func (a *App) InitUser(exePath string, noRC bool) (*InitResult, error) {
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return nil, fmt.Errorf("resolve executable: %w", err)
		}
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	exePath, _ = filepath.Abs(exePath)

	res := &InitResult{Executable: exePath}

	// 1. Apply default LAN+CN direct rules and AI forced-proxy rules idempotently.
	if added, err := a.ApplyDirectPreset("cn"); err == nil {
		res.DirectAdded = added
	} else {
		return nil, fmt.Errorf("apply default direct preset: %w", err)
	}
	if added, err := a.ApplyProxyPreset("ai"); err == nil {
		res.ProxyAdded = added
	} else {
		return nil, fmt.Errorf("apply default proxy preset: %w", err)
	}

	homeDir := a.Store.Owner.Home
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}

	// 2. Install user-level symlink ~/.local/bin/clashwerge and convenience alias ~/.local/bin/clashtx (no sudo).
	localBinDir := filepath.Join(homeDir, ".local", "bin")
	if err := os.MkdirAll(localBinDir, 0o755); err != nil {
		return nil, fmt.Errorf("create %s: %w", localBinDir, err)
	}
	linkAt := func(name string) (string, error) {
		target := filepath.Join(localBinDir, name)
		if exePath == target {
			return target, nil
		}
		if info, err := os.Lstat(target); err == nil {
			if info.Mode()&os.ModeSymlink != 0 || info.Mode().IsRegular() {
				if err := os.Remove(target); err != nil {
					return "", fmt.Errorf("replace %s: %w", target, err)
				}
			}
		}
		if err := os.Symlink(exePath, target); err != nil {
			return "", fmt.Errorf("symlink %s -> %s: %w", target, exePath, err)
		}
		return target, nil
	}
	symlinkPath, err := linkAt("clashwerge")
	if err != nil {
		return nil, err
	}
	res.Symlink = symlinkPath
	aliasPath, err := linkAt("clashtx")
	if err != nil {
		return nil, err
	}
	res.AliasSymlink = aliasPath

	// 3. Upsert marked shell config blocks in ~/.bashrc and (when present/active) ~/.zshrc + ~/.zshenv.
	if !noRC {
		binDir := filepath.Dir(exePath)
		rcBody := a.ShellInitSnippet(binDir)
		envBody := a.envLoadSnippet()

		bashrc := filepath.Join(homeDir, ".bashrc")
		zshrc := filepath.Join(homeDir, ".zshrc")
		zshenv := filepath.Join(homeDir, ".zshenv")
		shellBase := filepath.Base(os.Getenv("SHELL"))

		hasZsh := fileExists(zshrc) || shellBase == "zsh"
		hasBash := fileExists(bashrc) || shellBase == "bash" || !hasZsh

		if hasBash {
			if err := upsertMarkedBlock(bashrc, envBlockStart, envBlockEnd, envBody, true); err != nil {
				return nil, fmt.Errorf("update %s (env): %w", bashrc, err)
			}
			if err := upsertMarkedBlock(bashrc, rcBlockStart, rcBlockEnd, rcBody, false); err != nil {
				return nil, fmt.Errorf("update %s: %w", bashrc, err)
			}
			res.UpdatedRC = append(res.UpdatedRC, bashrc)
		}
		if hasZsh {
			if err := upsertMarkedBlock(zshenv, envBlockStart, envBlockEnd, envBody, false); err != nil {
				return nil, fmt.Errorf("update %s: %w", zshenv, err)
			}
			if err := upsertMarkedBlock(zshrc, rcBlockStart, rcBlockEnd, rcBody, false); err != nil {
				return nil, fmt.Errorf("update %s: %w", zshrc, err)
			}
			res.UpdatedRC = append(res.UpdatedRC, zshenv, zshrc)
		}

		if shellBase == "zsh" || (hasZsh && !hasBash) {
			res.ReloadHint = "source ~/.zshrc"
		} else {
			res.ReloadHint = "source ~/.bashrc"
		}
	}
	return res, nil
}

func (a *App) UninstallUser() (*InitResult, error) {
	homeDir := a.Store.Owner.Home
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	res := &InitResult{}

	symlinkPath := filepath.Join(homeDir, ".local", "bin", "clashwerge")
	if info, err := os.Lstat(symlinkPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(symlinkPath); err == nil {
			res.Symlink = symlinkPath
		}
	}
	aliasPath := filepath.Join(homeDir, ".local", "bin", "clashtx")
	if info, err := os.Lstat(aliasPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(aliasPath); err == nil {
			res.AliasSymlink = aliasPath
		}
	}

	for _, rc := range []string{
		filepath.Join(homeDir, ".bashrc"),
		filepath.Join(homeDir, ".zshrc"),
		filepath.Join(homeDir, ".zshenv"),
	} {
		if !fileExists(rc) {
			continue
		}
		changed1, err := removeMarkedBlock(rc, envBlockStart, envBlockEnd)
		if err != nil {
			return nil, err
		}
		changed2, err := removeMarkedBlock(rc, rcBlockStart, rcBlockEnd)
		if err != nil {
			return nil, err
		}
		if changed1 || changed2 {
			res.RemovedRC = append(res.RemovedRC, rc)
		}
	}
	return res, nil
}

// upsertMarkedBlock inserts or replaces a marker-delimited block atomically.
// It also strips legacy unmarked v2.0.0 shell-init blocks to prevent duplicates.
func upsertMarkedBlock(path, startMarker, endMarker, body string, prepend bool) error {
	var mode os.FileMode = 0o644
	var content string
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content = string(raw)
	} else if !os.IsNotExist(err) {
		return err
	}

	content = stripLegacyShellInit(content)
	block := startMarker + "\n" + strings.TrimSpace(body) + "\n" + endMarker

	if replaced, ok := replaceMarkedSection(content, startMarker, endMarker, block); ok {
		content = replaced
	} else if prepend {
		if strings.TrimSpace(content) == "" {
			content = block + "\n"
		} else {
			content = block + "\n\n" + strings.TrimLeft(content, "\n")
		}
	} else {
		trimmed := strings.TrimRight(content, "\n")
		if trimmed == "" {
			content = block + "\n"
		} else {
			content = trimmed + "\n\n" + block + "\n"
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".clashwerge.tmp"
	if err := os.WriteFile(tmp, []byte(content), mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func removeMarkedBlock(path, startMarker, endMarker string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	orig := string(raw)
	cleaned := stripLegacyShellInit(orig)
	next, ok := replaceMarkedSection(cleaned, startMarker, endMarker, "")
	if !ok && cleaned == orig {
		return false, nil
	}
	if ok {
		cleaned = next
	}
	cleaned = strings.TrimLeft(cleaned, "\n")
	for strings.Contains(cleaned, "\n\n\n") {
		cleaned = strings.ReplaceAll(cleaned, "\n\n\n", "\n\n")
	}
	tmp := path + ".clashwerge.tmp"
	if err := os.WriteFile(tmp, []byte(cleaned), info.Mode().Perm()); err != nil {
		return false, err
	}
	return true, os.Rename(tmp, path)
}

func replaceMarkedSection(content, startMarker, endMarker, replacement string) (string, bool) {
	startIdx := strings.Index(content, startMarker)
	if startIdx < 0 {
		return content, false
	}
	rest := content[startIdx:]
	endRel := strings.Index(rest, endMarker)
	if endRel < 0 {
		return content, false
	}
	endIdx := startIdx + endRel + len(endMarker)
	if replacement == "" {
		// Also trim one trailing newline to avoid accumulating blank lines.
		if endIdx < len(content) && content[endIdx] == '\n' {
			endIdx++
		}
		return content[:startIdx] + content[endIdx:], true
	}
	return content[:startIdx] + replacement + content[endIdx:], true
}

// stripLegacyShellInit removes an unmarked v2.0.0 `clashwerge shell-init >> ~/.zshrc` block.
func stripLegacyShellInit(content string) string {
	const legacyHeader = "# ClashWerge user-mode shell integration (Bash / Zsh)"
	lines := strings.Split(content, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == legacyHeader {
			// Skip only if NOT already inside a marked block.
			prevMarked := len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == rcBlockStart
			if !prevMarked {
				// Skip forward through the legacy snippet until the closing `fi` of proxy.env load.
				j := i + 1
				for j < len(lines) && j < i+25 {
					if strings.TrimSpace(lines[j]) == "fi" && j > i+12 {
						i = j
						break
					}
					j++
				}
				continue
			}
		}
		out = append(out, lines[i])
	}
	return strings.Join(out, "\n")
}
