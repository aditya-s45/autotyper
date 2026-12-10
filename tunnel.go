package main

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

var (
	tunnelMu      sync.RWMutex
	tunnelURL     string
	tunnelActive  bool
	tunnelProcess *os.Process
	tunnelRegexp  = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)
)

// getTunnelURL returns the active public Cloudflare tunnel URL
func getTunnelURL() string {
	tunnelMu.RLock()
	defer tunnelMu.RUnlock()
	return tunnelURL
}

// isTunnelActive returns true if the tunnel is connected and public URL is available
func isTunnelActive() bool {
	tunnelMu.RLock()
	defer tunnelMu.RUnlock()
	return tunnelActive && tunnelURL != ""
}

func getCloudflaredDownloadInfo() (downloadURL string, binName string, isTgz bool) {
	if runtime.GOOS == "darwin" {
		arch := "amd64"
		if runtime.GOARCH == "arm64" {
			arch = "arm64"
		}
		return fmt.Sprintf("https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-darwin-%s.tgz", arch), "cloudflared", true
	}
	return "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe", "cloudflared.exe", false
}

func getCloudflaredTargetDir() string {
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "AutoTyper", "bin")
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData = os.Getenv("APPDATA")
	}
	return filepath.Join(localAppData, "AutoTyper", "bin")
}

// ensureCloudflaredBinary finds or downloads cloudflared
func ensureCloudflaredBinary() (string, error) {
	// 1. Check if cloudflared is in system PATH
	if p, err := exec.LookPath("cloudflared"); err == nil {
		return p, nil
	}

	downloadURL, binName, isTgz := getCloudflaredDownloadInfo()
	targetDir := getCloudflaredTargetDir()
	targetPath := filepath.Join(targetDir, binName)

	if fi, err := os.Stat(targetPath); err == nil && fi.Size() > 10000000 {
		return targetPath, nil
	}

	// 2. On Windows, check if ScreenCapturer already has cloudflared downloaded
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			screenCapPath := filepath.Join(appData, "ScreenCapturer", "bin", "cloudflared.exe")
			if fi, err := os.Stat(screenCapPath); err == nil && fi.Size() > 10000000 {
				_ = os.MkdirAll(targetDir, 0755)
				if copyFile(screenCapPath, targetPath) == nil {
					return targetPath, nil
				}
				return screenCapPath, nil
			}
		}
	}

	// 3. Download from Cloudflare GitHub releases
	_ = os.MkdirAll(targetDir, 0755)
	logMsg("🌐", "Downloading cloudflared for cellular / remote pairing (~30MB, one-time)...", ColorCyan)

	client := &http.Client{Timeout: 3 * time.Minute}
	resp, err := client.Get(downloadURL)
	if err != nil {
		return "", fmt.Errorf("failed to download cloudflared: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned status: %s", resp.Status)
	}

	tmpPath := targetPath + ".tmp"
	if isTgz {
		if err := extractCloudflaredTgz(resp.Body, tmpPath); err != nil {
			_ = os.Remove(tmpPath)
			return "", err
		}
	} else {
		out, err := os.Create(tmpPath)
		if err != nil {
			return "", fmt.Errorf("failed to create temp file: %w", err)
		}
		_, err = io.Copy(out, resp.Body)
		out.Close()
		if err != nil {
			_ = os.Remove(tmpPath)
			return "", fmt.Errorf("failed writing cloudflared binary: %w", err)
		}
	}

	_ = os.Remove(targetPath)
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return "", fmt.Errorf("failed to finalize cloudflared binary: %w", err)
	}
	_ = os.Chmod(targetPath, 0755)

	logMsg("✅", "cloudflared ready!", ColorGreen)
	return targetPath, nil
}

func extractCloudflaredTgz(r io.Reader, dstPath string) error {
	gzr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("gzip reader error: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar reader error: %w", err)
		}
		if hdr.Typeflag == tar.TypeReg && (filepath.Base(hdr.Name) == "cloudflared" || strings.HasSuffix(hdr.Name, "/cloudflared")) {
			out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
			if err != nil {
				return fmt.Errorf("failed to create cloudflared file: %w", err)
			}
			_, copyErr := io.Copy(out, tr)
			out.Close()
			if copyErr != nil {
				return fmt.Errorf("failed extracting cloudflared: %w", copyErr)
			}
			return nil
		}
	}
	return fmt.Errorf("cloudflared binary not found in archive")
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

// startCloudflareTunnel spawns cloudflared in background and extracts the public URL
func startCloudflareTunnel(localPort int) {
	binPath, err := ensureCloudflaredBinary()
	if err != nil {
		logMsg("⚠️ ", fmt.Sprintf("Cloudflare tunnel disabled: %v", err), ColorYellow)
		return
	}

	logMsg("🌐", "Starting Cloudflare Quick Tunnel...", ColorCyan)

	localTarget := fmt.Sprintf("http://127.0.0.1:%d", localPort)
	cmd := silentCmd(binPath, "tunnel", "--url", localTarget, "--no-autoupdate")

	stderr, err := cmd.StderrPipe()
	if err != nil {
		logMsg("⚠️ ", fmt.Sprintf("Cloudflare stderr pipe error: %v", err), ColorYellow)
		return
	}
	cmd.Stdout = io.Discard

	if err := cmd.Start(); err != nil {
		logMsg("⚠️ ", fmt.Sprintf("Failed to start cloudflared: %v", err), ColorYellow)
		return
	}

	tunnelMu.Lock()
	tunnelProcess = cmd.Process
	tunnelMu.Unlock()

	// Parse stderr in goroutine to detect the public trycloudflare.com URL
	go func() {
		hasCaptured := false
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			if !hasCaptured {
				if match := tunnelRegexp.FindString(line); match != "" {
					hasCaptured = true
					tunnelMu.Lock()
					tunnelURL = match
					tunnelActive = true
					tunnelMu.Unlock()

					logMsg("🚀", fmt.Sprintf("Cellular / Remote Tunnel ready: %s", match), ColorGreen)
					if isConsoleAttached {
						fmt.Printf("  🌐  %sCellular / 4G/5G Pairing: %s%s%s\n", ColorCyan, ColorBold, match, ColorEnd)
					}
				}
			}
		}

		// Wait for process completion or termination
		_ = cmd.Wait()

		tunnelMu.Lock()
		tunnelActive = false
		tunnelMu.Unlock()
	}()
}

// stopCloudflareTunnel cleanly terminates the tunnel subprocess
func stopCloudflareTunnel() {
	tunnelMu.Lock()
	defer tunnelMu.Unlock()

	if tunnelProcess != nil {
		_ = tunnelProcess.Kill()
		tunnelProcess = nil
		tunnelActive = false
	}
	if runtime.GOOS == "windows" {
		_ = silentCmd("taskkill", "/F", "/IM", "cloudflared.exe").Run()
	} else {
		_ = silentCmd("pkill", "-x", "cloudflared").Run()
	}
}
