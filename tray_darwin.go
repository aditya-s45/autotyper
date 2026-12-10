//go:build darwin

package main

import (
	"fmt"
	"time"
)

func startSystemTray() {
	// Wait briefly for HTTP server to start, then open pairing dashboard in default browser
	time.Sleep(400 * time.Millisecond)
	openBrowser(fmt.Sprintf("http://localhost:%d/pair.html", HTTP_PORT))
}
