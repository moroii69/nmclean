package deleter

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"nmclean/types"
)

type Deleter struct {
	numWorkers int
}

func New() *Deleter {
	return &Deleter{
		numWorkers: runtime.NumCPU(),
	}
}

func (d *Deleter) Delete(ctx context.Context, modules []types.NodeModule, dryRun bool) <-chan types.DeleteResult {
	results := make(chan types.DeleteResult, 100)

	go func() {
		defer close(results)

		paths := make(chan string, 100)
		var wg sync.WaitGroup

		for i := 0; i < d.numWorkers; i++ {
			wg.Add(1)
			go d.worker(ctx, paths, results, dryRun, &wg)
		}

		for _, mod := range modules {
			if mod.Selected {
				select {
				case paths <- mod.Path:
				case <-ctx.Done():
					close(paths)
					wg.Wait()
					return
				}
			}
		}

		close(paths)
		wg.Wait()
	}()

	return results
}

func (d *Deleter) worker(ctx context.Context, paths <-chan string, results chan<- types.DeleteResult, dryRun bool, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case path, ok := <-paths:
			if !ok {
				return
			}

			err := d.deletePath(path, dryRun)
			results <- types.DeleteResult{
				Path:       path,
				BytesFreed: 0, // todo --- pass size here
				Error:      err,
			}
		case <-ctx.Done():
			return
		}
	}
}

func (d *Deleter) deletePath(path string, dryRun bool) error {
	if filepath.Base(path) != "node_modules" {
		return fmt.Errorf("not a node_modules directory: %s", path)
	}

	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("cannot delete symlink: %s", path)
	}

	if dryRun {
		fmt.Printf("[DRY RUN] Would delete: %s\n", path)
		return nil
	}

	return os.RemoveAll(path)
}
