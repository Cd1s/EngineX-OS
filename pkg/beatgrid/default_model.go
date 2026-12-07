package beatgrid

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"sync"
)

// DefaultOverrideModelPath is the optional runtime drop-in path where users can
// supply newer BeatGridX weights without reflashing firmware.
const DefaultOverrideModelPath = "/data/enginex/beatgrid-model.ebgw"

// OverrideModelPath controls the runtime override file path; update via
// SetOverrideModelPath in tests so concurrent readers stay race-free.
var OverrideModelPath = DefaultOverrideModelPath

const maxOverrideModelBytes = 64 << 20

// defaultModelBlob is the shipped student (v2s2: c1=16, c2=32, ch=64, blocks=10, kernel=3, stride=2, pool2=4).
//
//go:embed model.ebgw
var defaultModelBlob []byte

var (
	embeddedOnce  sync.Once
	embeddedModel *Model
	embeddedErr   error

	overrideMu       sync.Mutex
	overridePath     string
	overrideSize     int64
	overrideModNanos int64
	overrideModel    *Model
)

// SetOverrideModelPath sets OverrideModelPath under the model cache lock and
// returns a restore callback (intended for tests).
func SetOverrideModelPath(path string) func() {
	overrideMu.Lock()
	prev := OverrideModelPath
	OverrideModelPath = path
	overridePath, overrideModel = "", nil
	overrideMu.Unlock()
	return func() {
		overrideMu.Lock()
		OverrideModelPath = prev
		overridePath, overrideModel = "", nil
		overrideMu.Unlock()
	}
}

func loadEmbeddedModel() (*Model, error) {
	embeddedOnce.Do(func() {
		if len(defaultModelBlob) == 0 {
			embeddedErr = errors.New("beatgrid: no embedded model")
			return
		}
		embeddedModel, embeddedErr = LoadModel(defaultModelBlob)
	})
	return embeddedModel, embeddedErr
}

// DefaultModel returns the optional /data/enginex/beatgrid-model.ebgw override
// when present, falling back to the embedded model parsed once.
func DefaultModel() (*Model, error) {
	overrideMu.Lock()
	path := OverrideModelPath
	if path != "" {
		st, err := os.Stat(path)
		if err == nil {
			if !st.Mode().IsRegular() {
				overridePath, overrideModel = "", nil
				overrideMu.Unlock()
				return nil, fmt.Errorf("beatgrid: override model %s is not a regular file", path)
			}
			if st.Size() <= 0 || st.Size() > maxOverrideModelBytes {
				overridePath, overrideModel = "", nil
				overrideMu.Unlock()
				return nil, fmt.Errorf("beatgrid: override model %s size %d out of range", path, st.Size())
			}
			modNanos := st.ModTime().UnixNano()
			if overrideModel != nil && overridePath == path && overrideSize == st.Size() && overrideModNanos == modNanos {
				m := overrideModel
				overrideMu.Unlock()
				return m, nil
			}
			blob, rerr := os.ReadFile(path)
			if rerr != nil {
				overridePath, overrideModel = "", nil
				overrideMu.Unlock()
				return nil, fmt.Errorf("beatgrid: read override model %s: %w", path, rerr)
			}
			m, lerr := LoadModel(blob)
			if lerr != nil {
				overridePath, overrideModel = "", nil
				overrideMu.Unlock()
				return nil, fmt.Errorf("beatgrid: load override model %s: %w", path, lerr)
			}
			overridePath, overrideSize, overrideModNanos, overrideModel = path, st.Size(), modNanos, m
			overrideMu.Unlock()
			return m, nil
		}
		overridePath, overrideModel = "", nil
		if !errors.Is(err, os.ErrNotExist) {
			overrideMu.Unlock()
			return nil, fmt.Errorf("beatgrid: stat override model %s: %w", path, err)
		}
	}
	overrideMu.Unlock()
	return loadEmbeddedModel()
}
