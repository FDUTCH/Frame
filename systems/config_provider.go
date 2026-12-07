package systems

import (
	"io"
	"os"
)

// ConfigProvider provides the config data.
type ConfigProvider io.ReadCloser

// FileConfigProvider implements ConfigProvider.
type FileConfigProvider struct {
	f    *os.File
	path string
}

// NewFileConfigProvider ...
func NewFileConfigProvider(path string) ConfigProvider {
	return &FileConfigProvider{path: path}
}

// Read ...
func (cp *FileConfigProvider) Read(p []byte) (n int, err error) {
	if cp.f == nil {
		cp.f, err = os.Open(cp.path)
		if err != nil {
			return 0, err
		}
	}
	return cp.f.Read(p)
}

// Close ...
func (cp *FileConfigProvider) Close() error {
	return cp.f.Close()
}
