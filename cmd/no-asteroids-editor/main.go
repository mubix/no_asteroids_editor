package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"noasteroids-editor/internal/editor"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "No Asteroids Save Editor:", err)
		os.Exit(1)
	}
}
func run() error {
	folder := flag.String("folder", "", "Search only this Steam, userdata, account, remote folder, or save file")
	noBrowser := flag.Bool("no-browser", false, "Print the address without opening a browser")
	port := flag.Int("port", 0, "Loopback port (0 chooses an available port)")
	showVersion := flag.Bool("version", false, "Print the editor version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	if *port < 0 || *port > 65535 {
		return fmt.Errorf("port must be from 0 to 65535")
	}
	listener, e := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if e != nil {
		return e
	}
	defer listener.Close()
	var key [32]byte
	if _, e = rand.Read(key[:]); e != nil {
		return e
	}
	token := hex.EncodeToString(key[:])
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	quit := make(chan struct{}, 1)
	app := &editor.Server{Host: listener.Addr().String(), Token: token, Roots: editor.DefaultRoots(), BuildVersion: version, Quit: func() {
		select {
		case quit <- struct{}{}:
		default:
		}
	}}
	if *folder != "" {
		app.Roots = []string{*folder}
	}
	srv := &http.Server{Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	url := "http://" + app.Host + "/#" + token
	fmt.Printf("No Asteroids Save Editor %s\n\n%s\n\nKeep this window open while editing. Close it or use Quit editor to stop.\n", version, url)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	if !*noBrowser {
		go func() {
			if e := editor.OpenBrowser(url); e != nil {
				fmt.Fprintln(os.Stderr, "Could not open your browser. Paste the address above into it.")
			}
		}()
	}
	select {
	case <-ctx.Done():
	case <-quit:
	case e := <-done:
		if e != http.ErrServerClosed {
			return e
		}
		return nil
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}
