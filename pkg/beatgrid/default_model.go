package beatgrid

import (
	_ "embed"
	"errors"
	"sync"
)

// defaultModelBlob is the shipped student (ebg/export.py). Empty until a trained model is embedded.
var defaultModelBlob []byte

var (
	defaultOnce  sync.Once
	defaultModel *Model
	defaultErr   error
)

// DefaultModel returns the embedded model, parsed once.
func DefaultModel() (*Model, error) {
	defaultOnce.Do(func() {
		if len(defaultModelBlob) == 0 {
			defaultErr = errors.New("beatgrid: no embedded model")
			return
		}
		defaultModel, defaultErr = LoadModel(defaultModelBlob)
	})
	return defaultModel, defaultErr
}
