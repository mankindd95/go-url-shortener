package storage

import (
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentStorage(t *testing.T) {
	m := New()
	const count = 100
	var wg sync.WaitGroup
	for i := range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			original := "https://example.org/" + strconv.Itoa(i)
			id := m.Save("alice", original)
			if got, ok := m.Lookup(id); !ok || got != original {
				t.Errorf("lookup %q: %q, %v", id, got, ok)
			}
			_ = m.History("alice")
		}()
	}
	wg.Wait()
	links := m.History("alice")
	if len(links) != count {
		t.Fatalf("got %d links", len(links))
	}
	seen := make(map[string]bool)
	for _, link := range links {
		if seen[link.ID] {
			t.Fatalf("duplicate ID %q", link.ID)
		}
		seen[link.ID] = true
	}
	links[0] = Link{}
	if m.History("alice")[0].ID == "" {
		t.Fatal("history exposes internal slice")
	}
}
