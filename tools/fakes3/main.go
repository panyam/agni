// Command fakes3 serves an in-memory S3 for the browser suite's publishing spec (agni issue 2006).
// It makes the buckets it is told to, accepts any signature, and keeps nothing on disk.
//
//	go run ./tools/fakes3 -addr 127.0.0.1:9000 -bucket designs
package main

import (
	"flag"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "where to listen")
	buckets := flag.String("bucket", "designs", "the buckets to make, comma-separated")
	flag.Parse()
	backend := s3mem.New()
	for _, b := range strings.Split(*buckets, ",") {
		if err := backend.CreateBucket(b); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("fakes3 listening on http://%s", *addr)
	srv := &http.Server{Addr: *addr, Handler: gofakes3.New(backend).Server(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute, WriteTimeout: time.Minute}
	log.Fatal(srv.ListenAndServe())
}
