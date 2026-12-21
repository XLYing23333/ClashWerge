package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncProxyOmitsSocksAllProxyAndUnsetsIt(t *testing.T) {
	a := testApp(t)
	c, _ := a.Store.Config()
	c.SystemProxyEnabled = true
	if err := a.SyncProxy(c); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(a.Store.Paths.Config, "proxy.env"))
	if err != nil {
		t.Fatal(err)
	}
	envText := string(b)
	if strings.Contains(envText, "socks5://") || strings.Contains(envText, "export ALL_PROXY=") || strings.Contains(envText, "export all_proxy=") {
		t.Fatalf("proxy.env must not export socks5 ALL_PROXY: %s", envText)
	}
	if !strings.Contains(envText, "unset all_proxy ALL_PROXY") {
		t.Fatalf("proxy.env should explicitly unset all_proxy ALL_PROXY: %s", envText)
	}
	if !strings.Contains(envText, "export HTTPS_PROXY='http://127.0.0.1:") {
		t.Fatalf("proxy.env missing HTTPS_PROXY: %s", envText)
	}
}

func TestInitUserIdempotentOverwriteAndUninstall(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("SHELL", "/usr/bin/zsh")

	// Pre-populate .bashrc and .zshrc (including a legacy v2.0.0 shell-init block)
	bashrc := filepath.Join(fakeHome, ".bashrc")
	zshrc := filepath.Join(fakeHome, ".zshrc")
	zshenv := filepath.Join(fakeHome, ".zshenv")

	if err := os.WriteFile(bashrc, []byte("# existing bashrc\ncase $- in\n  *i*) ;;\n  *) return;;\nesac\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyZshrc := "# existing zshrc\n# ClashWerge user-mode shell integration (Bash / Zsh)\nexport PATH='/old':\"$PATH\"\nclashwerge-on() {\n  if [ -f '/old/proxy.env' ]; then\n    . '/old/proxy.env'\n    echo ok\n  else\n    return 1\n  fi\n}\nclashwerge-off() {\n  unset http_proxy\n}\nif [ -f '/old/proxy.env' ]; then\n  . '/old/proxy.env'\nfi\nexport FOO=bar\n"
	if err := os.WriteFile(zshrc, []byte(legacyZshrc), 0o644); err != nil {
		t.Fatal(err)
	}

	fakeExe := filepath.Join(fakeHome, "ClashWerge", "clashwerge")
	if err := os.MkdirAll(filepath.Dir(fakeExe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeExe, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	store, err := NewStore(Owner{UID: os.Getuid(), GID: os.Getgid(), Name: "tester", Home: fakeHome}, filepath.Join(fakeHome, ".clashwerge"))
	if err != nil {
		t.Fatal(err)
	}
	for _, geo := range []string{"geoip.metadb", "geosite.dat"} {
		if err := os.WriteFile(filepath.Join(store.Paths.Config, geo), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := New(store)
	a.validate = func([]byte) error { return nil }

	// Run InitUser twice to verify idempotent overwrite
	res1, err := a.InitUser(fakeExe, false)
	if err != nil {
		t.Fatal(err)
	}
	if res1.Symlink != filepath.Join(fakeHome, ".local", "bin", "clashwerge") {
		t.Fatalf("unexpected symlink path: %s", res1.Symlink)
	}
	if res1.AliasSymlink != filepath.Join(fakeHome, ".local", "bin", "clashtx") {
		t.Fatalf("unexpected alias symlink path: %s", res1.AliasSymlink)
	}
	if len(res1.DirectAdded) == 0 || len(res1.ProxyAdded) == 0 {
		t.Fatalf("expected default cn + ai presets applied on init: direct=%v proxy=%v", res1.DirectAdded, res1.ProxyAdded)
	}

	if _, err := a.InitUser(fakeExe, false); err != nil {
		t.Fatal(err)
	}

	// Verify ~/.bashrc has env block prepended before non-interactive guard and exactly one interactive block
	bashContent, _ := os.ReadFile(bashrc)
	bashText := string(bashContent)
	if strings.Count(bashText, rcBlockStart) != 1 || strings.Count(bashText, envBlockStart) != 1 {
		t.Fatalf("bashrc should contain exactly one marked block each:\n%s", bashText)
	}
	if strings.Index(bashText, envBlockStart) > strings.Index(bashText, "case $-") {
		t.Fatalf("bashrc env block must appear before non-interactive guard:\n%s", bashText)
	}

	// Verify ~/.zshrc replaced legacy block and kept user's export FOO=bar
	zshContent, _ := os.ReadFile(zshrc)
	zshText := string(zshContent)
	if strings.Count(zshText, rcBlockStart) != 1 {
		t.Fatalf("zshrc should contain exactly one marked block:\n%s", zshText)
	}
	if strings.Contains(zshText, "/old/proxy.env") {
		t.Fatalf("legacy shell-init block was not cleaned up:\n%s", zshText)
	}
	if !strings.Contains(zshText, "export FOO=bar") {
		t.Fatalf("user content in zshrc was lost:\n%s", zshText)
	}

	// Verify ~/.zshenv exists with proxy env block
	zshenvContent, err := os.ReadFile(zshenv)
	if err != nil || strings.Count(string(zshenvContent), envBlockStart) != 1 {
		t.Fatalf("zshenv missing proxy env block: err=%v content=%s", err, string(zshenvContent))
	}

	// Verify UninstallUser cleans symlink & blocks while preserving user content
	un, err := a.UninstallUser()
	if err != nil {
		t.Fatal(err)
	}
	if len(un.RemovedRC) != 3 {
		t.Fatalf("expected 3 rc files cleaned, got %v", un.RemovedRC)
	}
	if _, err := os.Lstat(res1.Symlink); !os.IsNotExist(err) {
		t.Fatal("symlink was not removed by UninstallUser")
	}
	if _, err := os.Lstat(res1.AliasSymlink); !os.IsNotExist(err) {
		t.Fatal("alias symlink clashtx was not removed by UninstallUser")
	}
	zshAfter, _ := os.ReadFile(zshrc)
	if strings.Contains(string(zshAfter), rcBlockStart) || !strings.Contains(string(zshAfter), "export FOO=bar") {
		t.Fatalf("unexpected zshrc after uninstall:\n%s", string(zshAfter))
	}
}
