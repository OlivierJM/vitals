package skill

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/olivierjm/vitals/provider"
)

// Runner orchestrates running skills across servers.
type Runner struct {
	skills      []Skill
	concurrency int
}

// NewRunner creates a runner with the given skills and concurrency limit.
func NewRunner(skills []Skill, concurrency int) *Runner {
	if concurrency <= 0 {
		concurrency = 5
	}
	return &Runner{skills: skills, concurrency: concurrency}
}

// RunOnServer runs all skills on a single server and returns the results.
func (r *Runner) RunOnServer(ctx context.Context, cmd provider.Commander, serverName string) ([]*Result, error) {
	var results []*Result
	for _, s := range r.skills {
		opts := Options{ServerName: serverName}
		result, err := s.Run(ctx, cmd, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  [%s] %s: %v\n", serverName, s.Name(), err)
			continue
		}
		results = append(results, result)
	}
	return results, nil
}

// RunAll runs all skills across multiple servers concurrently.
func (r *Runner) RunAll(ctx context.Context, providers map[string]provider.Commander) []*Result {
	var (
		mu      sync.Mutex
		results []*Result
		wg      sync.WaitGroup
		sem     = make(chan struct{}, r.concurrency)
	)

	for name, cmd := range providers {
		wg.Add(1)
		sem <- struct{}{}

		go func(name string, cmd provider.Commander) {
			defer wg.Done()
			defer func() { <-sem }()

			serverResults, _ := r.RunOnServer(ctx, cmd, name)

			mu.Lock()
			results = append(results, serverResults...)
			mu.Unlock()
		}(name, cmd)
	}

	wg.Wait()
	return results
}
