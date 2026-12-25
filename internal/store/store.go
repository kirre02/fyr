package store

import (
	"sync"

	"github.com/kirre02/fyr/internal/checker"
)

type Store struct {
	mu      sync.RWMutex
	urls    []string
	results map[string]checker.Result
}

func New(urls []string) *Store {
	s := &Store{
		urls:    urls,
		results: make(map[string]checker.Result, len(urls)),
	}

	for _, url := range urls {
		s.results[url] = checker.Result{
			URL:    url,
			Status: checker.StatusChecking,
		}
	}

	return s
}

func (s *Store) Set(r checker.Result) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.results[r.URL] = r
}

func (s *Store) All() []checker.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	all := make([]checker.Result, 0, len(s.urls))
	for _, url := range s.urls {
		all = append(all, s.results[url])
	}

	return all
}
