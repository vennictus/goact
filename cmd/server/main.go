package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 8080, "server port")
	dir := flag.String("dir", "web", "directory to serve")
	flag.Parse()

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("serving %s on http://localhost%s", *dir, addr)
	log.Fatal(http.ListenAndServe(addr, http.FileServer(http.Dir(*dir))))
}
