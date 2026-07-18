//go:build windows

package reflector

// ELF loading is not supported on Windows.
// This stub satisfies the compiler on Windows.

type elfLoader struct{}

func newELFLoader() *elfLoader { return &elfLoader{} }
func (l *elfLoader) Load(data []byte) (uintptr, error) { return 0, ErrUnsupportedArch }
func (l *elfLoader) Execute(entryPoint uintptr, args ...uintptr) error { return ErrUnsupportedArch }
func (l *elfLoader) Cleanup() error { return nil }
