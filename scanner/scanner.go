package scanner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"nmclean/types"
)

type Scanner struct {
	numWorkers int
}

func New() *Scanner {
	return &Scanner{
		numWorkers: runtime.NumCPU(),
	}
}

func (s *Scanner) Scan(ctx context.Context, root string) <-chan types.ScanResult {
	results := make(chan types.ScanResult, 100)

	go func() {
		defer close(results)

		paths := make(chan string, 1000)
		var wg sync.WaitGroup

		for i := 0; i < s.numWorkers; i++ {
			wg.Add(1)
			go s.worker(ctx, paths, results, &wg)
		}

		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if d.IsDir() && d.Name() == "node_modules" {
				info, err := d.Info()
				if err != nil {
					return nil
				}
				if info.Mode()&os.ModeSymlink != 0 {
					return nil
				}

				select {
				case paths <- path:
				case <-ctx.Done():
					return ctx.Err()
				}
			}

			return nil
		})

		close(paths)
		wg.Wait()

		if err != nil && err != context.Canceled {
			results <- types.ScanResult{Error: err}
		}
	}()

	return results
}

func (s *Scanner) worker(ctx context.Context, paths <-chan string, results chan<- types.ScanResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case path, ok := <-paths:
			if !ok {
				return
			}

			results <- types.ScanResult{
				Modules: []types.NodeModule{{Path: path}},
			}
		case <-ctx.Done():
			return
		}
	}
}
