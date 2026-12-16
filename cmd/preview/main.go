// Command preview renders the exact bundled interface in a local browser.
// It does not emulate the Android media session or produce sound.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/shenjing023/interlude/internal/catalog"
	"github.com/shenjing023/interlude/internal/ui"
)

func main() {
	key := flag.String("style", "sun", "sun, back, orbit, radio, coast, moon or catape")
	flag.Parse()
	theme, ok := catalog.ThemeFor(catalog.Style(*key))
	if !ok {
		log.Fatalf("unknown style %q", *key)
	}
	h, err := ui.Open(theme, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer h.Close()
	fmt.Println(h.URL)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	defer signal.Stop(c)
	<-c
}
