//go:build linux || darwin || freebsd

package reflector

// PE loading is not supported on non-Windows platforms.
// This stub satisfies the compiler on Linux/macOS/BSD.

type peLoader struct{}

func newPELoader() *peLoader { return &peLoader{} }
func (l *peLoader) Load(data []byte) (uintptr, error) { return 0, ErrUnsupportedArch }
func (l *peLoader) Execute(entryPoint uintptr, args ...uintptr) error { return ErrUnsupportedArch }
func (l *peLoader) Cleanup() error { return nil }
