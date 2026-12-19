//go:build !wasm

package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
)

//go:embed static/gomeboycolor
var webAssets embed.FS

var port *int = flag.Int("p", 8080, "the port to run the server on")

func main() {
	flag.Parse()

	assets, err := fs.Sub(webAssets, "static/gomeboycolor")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Open your web browser and navigate to: http://localhost:%d\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), http.FileServer(http.FS(assets))))
}
