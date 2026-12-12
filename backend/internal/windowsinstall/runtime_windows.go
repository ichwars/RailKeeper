package windowsinstall

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const webViewClient = "SOFTWARE\x5cMicrosoft\x5cEdgeUpdate\x5cClients\x5c{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"

func EvergreenAvailable() bool {
	found := false
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		key, err := registry.OpenKey(root, webViewClient, registry.QUERY_VALUE|registry.WOW64_32KEY)
		if err != nil {
			continue
		}
		version, _, err := key.GetStringValue("pv")
		_ = key.Close()
		if err == nil && version != "" && version != "0.0.0.0" {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	return err == nil && version != ""
}

func InstallEvergreen(ctx context.Context, bootstrapper string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	powerShell := filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe")
	verify := exec.CommandContext(ctx, powerShell, "-NoProfile", "-NonInteractive", "-Command",
		"$s=Get-AuthenticodeSignature -LiteralPath $env:RK_WEBVIEW2_BOOTSTRAPPER; "+
			"if ($s.Status -ne 'Valid' -or $s.SignerCertificate.GetNameInfo('SimpleName',$false) -cne 'Microsoft Corporation') { exit 1 }")
	verify.Env = append(os.Environ(), "RK_WEBVIEW2_BOOTSTRAPPER="+bootstrapper)
	if err := verify.Run(); err != nil {
		return fmt.Errorf("verify Microsoft WebView2 Bootstrapper: %w", err)
	}
	cmd := exec.CommandContext(ctx, bootstrapper, "/silent", "/install")
	if err := cmd.Run(); err != nil && !EvergreenAvailable() {
		return fmt.Errorf("install Microsoft WebView2 Runtime: %w", err)
	}
	if !EvergreenAvailable() {
		return errors.New("Microsoft WebView2 Runtime is still unavailable")
	}
	return nil
}

func NoticeDigest(german, english string) string {
	return strings.Join([]string{Digest(german), Digest(english)}, "-")
}
