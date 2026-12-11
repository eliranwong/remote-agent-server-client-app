package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"remote-agent-server/internal/agent"
	"remote-agent-server/internal/config"
	"remote-agent-server/internal/server"
)

type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ", ") }
func (s *stringSliceFlag) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func main() {
	var (
		configPath    string
		workspaces    stringSliceFlag
		serverName    string
		listenAddr    string
		port          int
		autoPort      bool
		token         string
		generateToken bool
		staticDir     string
		showVersion   bool
	)

	flag.StringVar(&configPath, "config", "", "Path to server.yaml or server.json configuration file")
	flag.Var(&workspaces, "workspace", "Workspace directory to expose (repeatable; format: /path or name=/path)")
	flag.StringVar(&serverName, "name", "", "Friendly server name shown in client apps")
	flag.StringVar(&listenAddr, "listen", "", "Listen address (e.g. 0.0.0.0:9420 or 127.0.0.1:9420)")
	flag.IntVar(&port, "port", 0, "TCP port to listen on (overrides listen port; default 9420)")
	flag.BoolVar(&autoPort, "auto-port", false, "Automatically pick the next free port if the requested port is in use")
	flag.StringVar(&token, "token", "", "Bearer auth token required by clients (or set AGENT_SERVER_TOKEN)")
	flag.BoolVar(&generateToken, "generate-token", false, "Generate a random auth token if none is configured")
	flag.StringVar(&staticDir, "static-dir", "", "Serve built web client files from this directory")
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("remote-agent-server v%s\n", server.Version)
		return
	}

	if generateToken && strings.TrimSpace(token) == "" && strings.TrimSpace(os.Getenv("AGENT_SERVER_TOKEN")) == "" {
		token = randomToken(24)
	}

	cfg, err := config.Load(config.CLIOptions{
		ConfigPath: configPath,
		Workspaces: workspaces,
		ServerName: serverName,
		Listen:     listenAddr,
		Port:       port,
		AutoPort:   autoPort,
		Token:      token,
		StaticDir:  staticDir,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	srv, err := server.Start(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}

	printBanner(cfg, srv)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	fmt.Println("\nShutting down remote-agent-server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Stop(ctx)
}

func randomToken(nBytes int) string {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("tok-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func printBanner(cfg *config.Config, srv *server.Server) {
	urls := server.FormatListenURLs(srv.Addr)
	fmt.Println("============================================================")
	fmt.Printf("  Remote Agent Server v%s  (%s)\n", server.Version, cfg.Server.Name)
	fmt.Println("============================================================")
	fmt.Printf("  Listening on: %s\n", srv.Addr)
	for i, u := range urls {
		if i == 0 {
			fmt.Printf("  Local URL:    %s\n", u)
		} else {
			fmt.Printf("  Network URL:  %s\n", u)
		}
	}
	if strings.TrimSpace(cfg.Server.Token) != "" {
		fmt.Printf("  Auth Token:   %s\n", cfg.Server.Token)
		pairURL := urls[len(urls)-1]
		fmt.Printf("  Pairing URI:  %s\n", server.PairingURI(cfg.Server.Name, pairURL, cfg.Server.Token))
	} else {
		fmt.Println("  Auth Token:   (disabled — consider setting --token or --generate-token)")
	}
	fmt.Println("------------------------------------------------------------")
	fmt.Println("  Workspaces:")
	for _, ws := range cfg.Workspaces {
		mode := "all folders"
		if !ws.Files.IsWildcardRoots() {
			roots := make([]string, 0, len(ws.Files.Roots))
			for _, r := range ws.Files.Roots {
				roots = append(roots, r.Path)
			}
			mode = "roots: " + strings.Join(roots, ", ")
		}
		fmt.Printf("    • %s %s [%s] -> %s (%s)\n", ws.Icon, ws.Name, ws.ID, ws.Path, mode)
	}
	fmt.Println("------------------------------------------------------------")
	var avail []string
	for _, b := range agent.Backends() {
		if b.Available {
			avail = append(avail, b.Label+" ("+b.ID+")")
		}
	}
	if len(avail) == 0 {
		fmt.Println("  Agent CLIs:   none detected on PATH")
	} else {
		fmt.Printf("  Agent CLIs:   %s\n", strings.Join(avail, ", "))
	}
	fmt.Println("============================================================")
}
