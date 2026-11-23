package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"mull/internal/core"
)

// pollEvery is how often the watcher looks at the registry and each mull
// branch while a page is listening.
var pollEvery = 2 * time.Second

// buildID names this build: the version and the embedded page. A page that
// sees a new one after reconnecting reloads itself onto it.
func buildID(version string, static fs.FS) string {
	h := sha256.New()
	_ = fs.WalkDir(static, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(static, path)
		fmt.Fprintf(h, "%s %d\n", path, len(b))
		h.Write(b)
		return err
	})
	return version + "-" + hex.EncodeToString(h.Sum(nil))[:12]
}

// watcher tells listening pages when the registry or any mull branch moves.
// It polls only while a page listens, once for all of them.
type watcher struct {
	repos Repos
	mu    sync.Mutex
	subs  map[chan struct{}]bool
}

func (w *watcher) subscribe() chan struct{} {
	c := make(chan struct{}, 1)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.subs == nil {
		w.subs = map[chan struct{}]bool{}
	}
	if len(w.subs) == 0 {
		go w.poll()
	}
	w.subs[c] = true
	return c
}

func (w *watcher) unsubscribe(c chan struct{}) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.subs, c)
}

func (w *watcher) poll() {
	last := w.look()
	for {
		time.Sleep(pollEvery)
		w.mu.Lock()
		n := len(w.subs)
		w.mu.Unlock()
		if n == 0 {
			return
		}
		now := w.look()
		if now == last {
			continue
		}
		last = now
		w.mu.Lock()
		for c := range w.subs {
			select {
			case c <- struct{}{}:
			default:
			}
		}
		w.mu.Unlock()
	}
}

// look is the registry and each repository's mull head, as one string.
func (w *watcher) look() string {
	paths, err := w.repos()
	if err != nil {
		return "registry: " + err.Error()
	}
	var b strings.Builder
	for _, p := range paths {
		head := ""
		if m, err := core.Open(p); err == nil {
			head, _ = m.Head()
		}
		fmt.Fprintf(&b, "%s %s\n", p, head)
	}
	return b.String()
}

// events is GET /api/events: a stream that says hello with the build, then
// change whenever the registry or a mull branch moves.
func (w *watcher) events(build string) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		flush, ok := rw.(http.Flusher)
		if !ok {
			writeError(rw, &core.Error{Code: core.CodeNotAllowed, Msg: "this connection can't stream events"})
			return
		}
		c := w.subscribe()
		defer w.unsubscribe(c)
		rw.Header().Set("Content-Type", "text/event-stream")
		rw.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(rw, "retry: 1000\nevent: hello\ndata: {\"build\":%q}\n\n", build)
		flush.Flush()
		ping := time.NewTicker(25 * time.Second)
		defer ping.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-c:
				fmt.Fprint(rw, "event: change\ndata: {}\n\n")
			case <-ping.C:
				fmt.Fprint(rw, ": ping\n\n")
			}
			flush.Flush()
		}
	}
}
