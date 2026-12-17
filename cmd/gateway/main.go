// Command gateway serves the optional Interlude source connection after an
// operator obtains platform credentials. It does not bundle any credentials.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/shenjing023/interlude/internal/gateway"
	"github.com/shenjing023/interlude/internal/sources"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var music gateway.NetEase
	if f := os.Getenv("INTERLUDE_NCM_CREDENTIALS"); f != "" {
		stat, err := os.Stat(f)
		if err != nil || !stat.Mode().IsRegular() || stat.Size() > 65536 || stat.Mode().Perm()&0077 != 0 {
			log.Fatal("NetEase credential seed must be a private regular file")
		}
		secret, err := os.ReadFile(f)
		if err != nil || len(secret) == 0 {
			log.Fatal("cannot read NetEase developer credential seed")
		}
		p, err := exec.LookPath("ncm-cli")
		if err != nil {
			log.Fatal("install the supported official ncm-cli before enabling NetEase")
		}
		p, err = filepath.Abs(p)
		if err != nil {
			log.Fatal("cannot resolve ncm-cli")
		}
		root, err := os.MkdirTemp("", "interlude-accounts-")
		if err != nil {
			log.Fatal("create isolated account directory")
		}
		defer os.RemoveAll(root)
		music = gateway.CLI{Root: root, Bin: p, Credentials: secret}
	}
	h, err := gateway.New(ctx, os.Getenv("INTERLUDE_ACCESS_CODE"), music, sources.YouTubeSearch{APIKey: os.Getenv("INTERLUDE_YOUTUBE_KEY")})
	if err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("INTERLUDE_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8199"
	}
	httpd := &http.Server{
		Addr: addr, Handler: h,
		ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8 << 10,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		_ = httpd.Shutdown(shutdown)
	}()
	log.Print("Interlude gateway listening on local address ", addr)
	if err = httpd.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
