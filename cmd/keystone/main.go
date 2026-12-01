// Command keystone serves a project and the web client.
//
//	keystone -project plan.json [-addr 127.0.0.1:8080] [-web web]
//	keystone -generate 10000 [-seed 1]
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"keystone/internal/gen"
	"keystone/internal/model"
	"keystone/internal/projfile"
	"keystone/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	path := flag.String("project", "", "project file to open")
	generate := flag.Int("generate", 0, "serve a generated finish-to-start schedule of this many activities")
	seed := flag.Int64("seed", 1, "seed for -generate")
	web := flag.String("web", "web", "directory holding index.html and the compiled client")
	flag.Parse()

	var p *model.Project
	switch {
	case *path != "":
		var err error
		if p, err = projfile.Load(*path); err != nil {
			log.Fatalf("keystone: %v", err)
		}
	case *generate > 1:
		o := gen.Defaults(*generate, *seed)
		o.FSOnly = true
		p = gen.Generate(o)
	default:
		log.Fatal("keystone: give -project FILE or -generate N")
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(p, *web),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("keystone: %q (%d activities) on http://%s/", p.Name, len(p.Activities), *addr)
	log.Fatal(srv.ListenAndServe())
}
