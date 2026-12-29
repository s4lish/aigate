package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"aigate/internal/config"
	"aigate/internal/proxy"
)

func main() {
	defaultAddr := os.Getenv("AIGATE_ADDR")
	if defaultAddr == "" {
		defaultAddr = "127.0.0.1:8080"
	}
	defaultData := os.Getenv("AIGATE_DATA")
	if defaultData == "" {
		defaultData = "data"
	}
	addr := flag.String("addr", defaultAddr, "listen address (e.g. 127.0.0.1:8080)")
	dataDir := flag.String("data", defaultData, "directory for config.json and stats.json")
	open := flag.Bool("open", false, "open the dashboard in the default browser")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("AIGate %s\n", config.Version)
		return
	}

	store, created, err := config.Open(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "AIGate: failed to load config: %v\n", err)
		os.Exit(1)
	}
	absData, _ := filepath.Abs(*dataDir)
	stats, statsErr := proxy.NewStats(filepath.Join(absData, "stats.json"))
	if statsErr != nil {
		fmt.Fprintf(os.Stderr, "AIGate: warning: stats file could not be read (%v); starting with fresh stats\n", statsErr)
	}

	app := proxy.NewApp(store, stats, nil)
	app.LoadBilling(filepath.Join(absData, "billing.json"))
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "AIGate: cannot listen on %s: %v\n", *addr, err)
		fmt.Fprintf(os.Stderr, "Is another program using this port? Try: aigate.exe -addr 127.0.0.1:8081\n")
		os.Exit(1)
	}

	displayHost, displayPort := displayAddress(ln.Addr().String(), *addr)
	baseURL := "http://" + displayHost + ":" + displayPort
	cfg := store.Snapshot()

	fmt.Println("")
	fmt.Printf("  AIGate %s - unified AI proxy\n", config.Version)
	fmt.Println("  ------------------------------------------------------------")
	fmt.Printf("  Dashboard  : %s\n", baseURL)
	fmt.Printf("  OpenAI API : %s/v1\n", baseURL)
	fmt.Printf("  Claude API : %s   (POST /v1/messages)\n", baseURL)
	if len(cfg.AccessKeys) > 0 {
		fmt.Printf("  Access key : %s\n", cfg.AccessKeys[0].Key)
	}
	if !isLoopbackHost(displayHost) || strings.HasPrefix(*addr, "0.0.0.0") || strings.HasPrefix(*addr, "[::]") || strings.HasPrefix(*addr, ":") {
		fmt.Printf("  Admin token: %s   (required for dashboard login over LAN)\n", cfg.AdminToken)
	}
	fmt.Printf("  Data dir   : %s\n", absData)
	fmt.Printf("  Providers  : %d configured\n", len(cfg.Providers))
	if created {
		fmt.Println("  First run: a new config.json and access key were created.")
	}
	fmt.Println("  Press Ctrl+C to stop.")
	fmt.Println("")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go stats.RunSaver(ctx)
	go app.RunBilling(ctx)

	srv := &http.Server{
		Handler:           app,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(ln)
	}()

	if *open {
		go func() {
			time.Sleep(250 * time.Millisecond)
			openBrowser(baseURL)
		}()
	}

	select {
	case <-ctx.Done():
		fmt.Println("\nShutting down AIGate...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		_ = srv.Shutdown(shutdownCtx)
		cancel()
		_ = stats.Save()
		app.SaveBilling()
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "AIGate: server error: %v\n", err)
			os.Exit(1)
		}
	}
}

func displayAddress(listenAddr, requested string) (host, port string) {
	h, p, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "127.0.0.1", "8080"
	}
	host = h
	switch h {
	case "", "0.0.0.0", "::", "[::]":
		host = "127.0.0.1"
	case "::1":
		host = "[::1]"
	}
	return host, p
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
