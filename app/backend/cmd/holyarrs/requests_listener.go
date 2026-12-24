package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
)

// startRequestsListener starts an optional second listener restricted by
// accounts.RequestsWall when c.RequestsAddr is configured.
func startRequestsListener(ctx context.Context, c config, swap *swapHandler) (func(), error) {
	if c.RequestsAddr == "" {
		return func() {}, nil
	}
	ln, err := net.Listen("tcp", c.RequestsAddr)
	if err != nil {
		return nil, err
	}
	var h http.Handler = accounts.RequestsWall(swap)
	if c.URLBase != "" {
		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != c.URLBase && !strings.HasPrefix(r.URL.Path, c.URLBase+"/") {
				http.NotFound(w, r)
				return
			}
			chk := r.Clone(r.Context())
			chk.URL.Path = strings.TrimPrefix(r.URL.Path, c.URLBase)
			if chk.URL.Path == "" {
				chk.URL.Path = "/"
			}
			if !accounts.IsRequestsRoute(chk) {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
			swap.ServeHTTP(w, r)
		})
	}
	srv := newServer(c.RequestsAddr, h)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("requests listener: %v", err)
		}
	}()
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sh)
	}()
	log.Printf("holyarrs: requests-only listener on %s%s", ln.Addr(), c.URLBase)
	return func() { _ = srv.Close() }, nil
}
