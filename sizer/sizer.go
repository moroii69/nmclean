package sizer

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"nmclean/types"
)

type Sizer struct {
	numWorkers int
}

func New() *Sizer {
	return &Sizer{
		numWorkers: runtime.NumCPU(),
	}
}

func (s *Sizer) Size(ctx context.Context, paths <-chan string) <-chan types.SizeResult {
	results := make(chan types.SizeResult, 100)

	go func() {
		defer close(results)

		var wg sync.WaitGroup

		for i := 0; i < s.numWorkers; i++ {
			wg.Add(1)
			go s.worker(ctx, paths, results, &wg)
		}

		wg.Wait()
	}()

	return results
}

func (s *Sizer) worker(ctx context.Context, paths <-chan string, results chan<- types.SizeResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case path, ok := <-paths:
			if !ok {
				return
			}

			size, err := s.calculateSize(ctx, path)
			results <- types.SizeResult{
				Path:  path,
				Size:  size,
				Error: err,
			}
		case <-ctx.Done():
			return
		}
	}
}

func (s *Sizer) calculateSize(ctx context.Context, root string) (int64, error) {
	var size int64

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return nil
			}
			size += info.Size()
		}

		return nil
	})

	return size, err
}
