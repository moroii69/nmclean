package types

type NodeModule struct {
	Path     string
	Size     int64
	Selected bool
}

type Config struct {
	Path    string
	DryRun  bool
	Verbose bool
}

type ScanResult struct {
	Modules []NodeModule
	Error   error
}

type SizeResult struct {
	Path  string
	Size  int64
	Error error
}

type DeleteResult struct {
	Path       string
	BytesFreed int64
	Error      error
}
