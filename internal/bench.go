package internal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"
)

// Result holds one model's benchmark result.
// TimedOut marks a timeout error and is excluded from JSON.
type Result struct {
	Model        string `json:"model"`
	Output       string `json:"output"`
	Intermediate string `json:"intermediate"`
	Error        string `json:"error"`
	Stats        *Stats `json:"stats,omitempty"`
	TimedOut     bool   `json:"-"`
}

// ReadPrompt reads the prompt from r until EOF.
func ReadPrompt(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}

// WriteResults writes one JSON array of results to w.
func WriteResults(w io.Writer, results []Result) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = w.Write(data)
	return err
}

// Run benchmarks prompt against models in argument order.
// It limits concurrent requests to concurrency and continues past per-model errors.
func Run(client *Client, models []string, prompt string, concurrency int, timeout time.Duration) []Result {
	results := make([]Result, len(models))
	if concurrency < 1 {
		concurrency = 1
	}
	jobs := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, model := range models {
		wg.Add(1)
		go func(i int, model string) {
			defer wg.Done()
			jobs <- struct{}{}
			defer func() { <-jobs }()
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			output, intermediate, final, err := client.Generate(ctx, model, prompt)
			r := Result{Model: model, Output: output, Intermediate: intermediate}
			if err != nil {
				r.Error = err.Error()
				r.TimedOut = IsTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded)
			}
			if final != nil {
				r.Stats = ConvertStats(final)
			}
			results[i] = r
		}(i, model)
	}
	wg.Wait()
	return results
}
