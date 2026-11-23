package ui

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mull/internal/core"
	"mull/internal/gittest"
)

// readEvent reads the stream up to the next event's name and data.
func readEvent(t *testing.T, r *bufio.Reader) (string, string) {
	t.Helper()
	var name, data string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("reading the stream: %v", err)
		}
		line = strings.TrimRight(line, "\n")
		switch {
		case line == "" && name != "":
			return name, data
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = strings.TrimPrefix(line, "data: ")
		}
	}
}

func TestEventsSayHelloThenChange(t *testing.T) {
	pollEvery = 20 * time.Millisecond
	dir := gittest.NewRepo(t)
	m, err := core.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Init("main", "main"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Handler(func() ([]string, error) { return []string{dir}, nil }, "v1"))
	defer srv.Close()
	req, _ := http.NewRequest("GET", strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)+"/api/events", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}
	r := bufio.NewReader(res.Body)
	if name, data := readEvent(t, r); name != "hello" || !strings.Contains(data, `"build":"v1-`) {
		t.Fatalf("first event = %s %s, want hello with the build", name, data)
	}
	time.Sleep(3 * pollEvery) // the watcher has its first look
	if _, err := m.ConfigSet("parallel", "3", true); err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 1)
	go func() { name, _ := readEvent(t, r); got <- name }()
	select {
	case name := <-got:
		if name != "change" {
			t.Fatalf("after a write, event = %s, want change", name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no change event after a write to the mull branch")
	}
}
