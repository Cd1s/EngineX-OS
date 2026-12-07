// Package beatgrid is the EngineX AI Beatgrid Engine: a small beat/downbeat network on a log-mel
// frontend, a DJ grid fitter (constant or fluid tempo, bar phase), DSP fine alignment and a grid audit.
// Everything runs offline at analysis time in pure Go (no cgo); results are persisted by the caller.
package beatgrid

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

// ModelConfig mirrors the training configuration (ebg/train.py Student).
type ModelConfig struct {
	C1      int     `json:"c1"`
	C2      int     `json:"c2"`
	Ch      int     `json:"ch"`
	Blocks  int     `json:"blocks"`
	Kernel  int     `json:"kernel"`
	Dropout float64 `json:"dropout"`
	Stride  int     `json:"stride"`
	// Pool2 is the second frequency max-pool (32 bins -> 32/Pool2); 0 means 4 (models before it existed).
	Pool2 int `json:"pool2"`
}

type tensorInfo struct {
	Name  string `json:"name"`
	Shape []int  `json:"shape"`
}

// Model holds folded float32 weights.
type Model struct {
	Cfg     ModelConfig
	t       map[string][]float32
	nMels   int
	melPool int // frequency bins after the two max-pools
}

const (
	melBins          = 128
	maxModelChannels = 1024
	maxModelKernel   = 63
	maxTensorDim     = 1 << 20
	maxTensorDims    = 8
	maxTensorFloats  = 16 << 20 // 64 MiB of float32 (matches maxOverrideModelBytes)
)

// checkedMulCount multiplies positive dims in uint64, rejecting dimensions outside
// [1, maxTensorDim], overflow, or products exceeding limit (and 32-bit int32 byte bounds).
func checkedMulCount(limit uint64, dims ...int) (int, bool) {
	if len(dims) == 0 || len(dims) > maxTensorDims {
		return 0, false
	}
	prod := uint64(1)
	for _, d := range dims {
		if d <= 0 || d > maxTensorDim {
			return 0, false
		}
		ud := uint64(d)
		if ud > limit || prod > limit/ud {
			return 0, false
		}
		prod *= ud
	}
	if prod > uint64(math.MaxInt32/4) {
		return 0, false
	}
	return int(prod), true
}

func buildExpectedTensors(c ModelConfig, melPool int) (map[string]int, bool) {
	want := make(map[string]int, 12+2*c.Blocks)
	var total uint64
	add := func(name string, dims ...int) bool {
		cnt, ok := checkedMulCount(maxTensorFloats, dims...)
		if !ok {
			return false
		}
		uc := uint64(cnt)
		if uc > maxTensorFloats || total > maxTensorFloats-uc {
			return false
		}
		total += uc
		want[name] = cnt
		return true
	}
	if !add("conv1.w", c.C1, 9) || !add("conv1.b", c.C1) ||
		!add("dw2.w", c.C1, 9) || !add("dw2.b", c.C1) ||
		!add("pw2.w", c.C2, c.C1) || !add("pw2.b", c.C2) ||
		!add("proj.w", c.Ch, c.C2, melPool) || !add("proj.b", c.Ch) ||
		!add("bnp.scale", c.Ch) || !add("bnp.shift", c.Ch) ||
		!add("head.w", 2, c.Stride, c.Ch) || !add("head.b", 2, c.Stride) {
		return nil, false
	}
	for i := 0; i < c.Blocks; i++ {
		if !add(fmt.Sprintf("tcn%d.w", i), c.Ch, c.Ch, c.Kernel) ||
			!add(fmt.Sprintf("tcn%d.b", i), c.Ch) {
			return nil, false
		}
	}
	return want, true
}

// LoadModel parses an EBGW blob (ebg/export.py).
func LoadModel(blob []byte) (*Model, error) {
	if len(blob) < 12 || string(blob[:4]) != "EBGW" {
		return nil, errors.New("beatgrid: not an EBGW model")
	}
	if v := binary.LittleEndian.Uint32(blob[4:]); v != 1 {
		return nil, fmt.Errorf("beatgrid: unsupported model version %d", v)
	}
	hdrLen := binary.LittleEndian.Uint32(blob[8:])
	if hdrLen == 0 || uint64(hdrLen) > uint64(len(blob)-12) {
		return nil, errors.New("beatgrid: corrupt model header")
	}
	n := int(hdrLen)
	var meta struct {
		Cfg     ModelConfig  `json:"cfg"`
		Tensors []tensorInfo `json:"tensors"`
	}
	if err := json.NewDecoder(bytes.NewReader(blob[12 : 12+n])).Decode(&meta); err != nil {
		return nil, fmt.Errorf("beatgrid: model header: %w", err)
	}
	c := meta.Cfg
	if c.Pool2 == 0 {
		c.Pool2 = 4
	}
	if c.Pool2 != 1 && c.Pool2 != 2 && c.Pool2 != 4 {
		return nil, fmt.Errorf("beatgrid: bad model pool2 %d", c.Pool2)
	}
	if c.C1 <= 0 || c.C1 > maxModelChannels || c.C2 <= 0 || c.C2 > maxModelChannels || c.Ch <= 0 || c.Ch > maxModelChannels ||
		c.Blocks <= 0 || c.Blocks > 16 || c.Kernel <= 0 || c.Kernel > maxModelKernel || c.Kernel%2 == 0 || c.Stride <= 0 || c.Stride > 8 {
		return nil, fmt.Errorf("beatgrid: bad model config %+v", c)
	}
	melPool := melBins / 4 / c.Pool2
	want, ok := buildExpectedTensors(c, melPool)
	if !ok {
		return nil, fmt.Errorf("beatgrid: bad model config %+v", c)
	}
	m := &Model{Cfg: c, t: map[string][]float32{}, nMels: melBins, melPool: melPool}
	off := 12 + n
	var totalRead uint64
	for _, ti := range meta.Tensors {
		cnt, ok := checkedMulCount(maxTensorFloats, ti.Shape...)
		if !ok {
			return nil, fmt.Errorf("beatgrid: bad tensor shape %s %v", ti.Name, ti.Shape)
		}
		avail := (len(blob) - off) / 4
		if cnt > avail {
			return nil, fmt.Errorf("beatgrid: model truncated at %s", ti.Name)
		}
		if _, dup := m.t[ti.Name]; dup {
			return nil, fmt.Errorf("beatgrid: duplicate tensor %s", ti.Name)
		}
		if wantCnt, expected := want[ti.Name]; expected && cnt != wantCnt {
			return nil, fmt.Errorf("beatgrid: tensor %s has %d values, want %d", ti.Name, cnt, wantCnt)
		}
		if uc := uint64(cnt); uc > maxTensorFloats || totalRead > maxTensorFloats-uc {
			return nil, fmt.Errorf("beatgrid: model exceeds tensor budget at %s", ti.Name)
		} else {
			totalRead += uc
		}
		v := make([]float32, cnt)
		for i := range v {
			v[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[off+4*i:]))
		}
		off += 4 * cnt
		m.t[ti.Name] = v
	}
	if off != len(blob) {
		return nil, errors.New("beatgrid: trailing model data")
	}
	for k, cnt := range want {
		if len(m.t[k]) != cnt {
			return nil, fmt.Errorf("beatgrid: tensor %s has %d values, want %d", k, len(m.t[k]), cnt)
		}
	}
	return m, nil
}

func elu(x float32) float32 {
	if x > 0 {
		return x
	}
	return float32(math.Expm1(float64(x)))
}

// Forward runs the network on a log-mel spectrogram (T frames x 128, row-major) and returns
// sigmoid beat and downbeat activations (T each). tick is called periodically for throttling.
func (m *Model) Forward(mel []float32, T int, tick func() error) (beat, down []float32, err error) {
	if m == nil || m.Cfg.C1 <= 0 || m.Cfg.C2 <= 0 || m.Cfg.Ch <= 0 || m.Cfg.Stride <= 0 ||
		T <= 0 || len(mel)%melBins != 0 || len(mel)/melBins != T ||
		uint64(T) > uint64(math.MaxInt32/4)/uint64(m.Cfg.Ch) {
		return nil, nil, errors.New("beatgrid: bad spectrogram size")
	}
	if tick == nil {
		tick = func() error { return nil }
	}
	c := m.Cfg
	F1 := melBins / 4  // after first pool
	F2 := F1 / c.Pool2 // after second pool
	P2 := c.Pool2
	conv1w, conv1b := m.t["conv1.w"], m.t["conv1.b"]
	dw2w, dw2b := m.t["dw2.w"], m.t["dw2.b"]
	pw2w, pw2b := m.t["pw2.w"], m.t["pw2.b"]
	projw, projb := m.t["proj.w"], m.t["proj.b"]

	// Stage 1 per frame: conv1 (3x3, pad 1) + ELU + maxpool(1,4) -> p1[t] = [C1][F1].
	// ELU is monotonic, so the max is taken before the activation (exact).
	padded := [3][]float32{make([]float32, melBins+2), make([]float32, melBins+2), make([]float32, melBins+2)}
	pre := make([]float32, melBins)
	stage1 := func(t int, out []float32) {
		for dt := 0; dt < 3; dt++ {
			row := padded[dt]
			tt := t + dt - 1
			if tt < 0 || tt >= T {
				for i := range row {
					row[i] = 0
				}
				continue
			}
			copy(row[1:melBins+1], mel[tt*melBins:(tt+1)*melBins])
		}
		r0, r1, r2 := padded[0], padded[1], padded[2]
		for ch := 0; ch < c.C1; ch++ {
			w := conv1w[ch*9 : ch*9+9]
			w0, w1, w2, w3, w4, w5, w6, w7, w8 := w[0], w[1], w[2], w[3], w[4], w[5], w[6], w[7], w[8]
			bias := conv1b[ch]
			for f := 0; f < melBins; f++ {
				a, b, cc := r0[f:f+3], r1[f:f+3], r2[f:f+3]
				pre[f] = bias + w0*a[0] + w1*a[1] + w2*a[2] + w3*b[0] + w4*b[1] + w5*b[2] + w6*cc[0] + w7*cc[1] + w8*cc[2]
			}
			o := out[ch*F1 : (ch+1)*F1]
			for fb := range o {
				q := pre[fb*4 : fb*4+4]
				m := q[0]
				if q[1] > m {
					m = q[1]
				}
				if q[2] > m {
					m = q[2]
				}
				if q[3] > m {
					m = q[3]
				}
				o[fb] = elu(m)
			}
		}
	}
	// ring of three stage-1 frames (t-1, t, t+1)
	ring := [3][]float32{make([]float32, c.C1*F1), make([]float32, c.C1*F1), make([]float32, c.C1*F1)}
	zero := make([]float32, c.C1*F1)
	valid := [3]int{-2, -2, -2}
	get1 := func(t int) []float32 {
		if t < 0 || t >= T {
			return zero
		}
		i := t % 3
		if valid[i] != t {
			stage1(t, ring[i])
			valid[i] = t
		}
		return ring[i]
	}
	dwOut := make([]float32, c.C1*F1)
	pwOut := make([]float32, c.C2*F1)
	flat := make([]float32, c.C2*F2)
	proj := make([]float32, T*c.Ch) // [T][Ch]
	for t := 0; t < T; t++ {
		prev, cur, next := get1(t-1), get1(t), get1(t+1)
		frames := [3][]float32{prev, cur, next}
		// depthwise 3x3
		for ch := 0; ch < c.C1; ch++ {
			w := dw2w[ch*9 : ch*9+9]
			for f := 0; f < F1; f++ {
				s := dw2b[ch]
				for dt := 0; dt < 3; dt++ {
					row := frames[dt][ch*F1:]
					for df := 0; df < 3; df++ {
						ff := f + df - 1
						if ff < 0 || ff >= F1 {
							continue
						}
						s += w[dt*3+df] * row[ff]
					}
				}
				dwOut[ch*F1+f] = s
			}
		}
		// pointwise C1 -> C2 + ELU
		for o := 0; o < c.C2; o++ {
			w := pw2w[o*c.C1 : (o+1)*c.C1]
			dst := pwOut[o*F1 : (o+1)*F1]
			for f := range dst {
				dst[f] = pw2b[o]
			}
			for i := 0; i < c.C1; i++ {
				wi := w[i]
				src := dwOut[i*F1 : (i+1)*F1]
				for f := range dst {
					dst[f] += wi * src[f]
				}
			}
			for f := 0; f < F2; f++ {
				q := dst[f*P2 : f*P2+P2]
				m := q[0]
				for _, v := range q[1:] {
					if v > m {
						m = v
					}
				}
				flat[o*F2+f] = elu(m)
			}
		}
		// projection
		dst := proj[t*c.Ch : (t+1)*c.Ch]
		for o := 0; o < c.Ch; o++ {
			w := projw[o*len(flat) : (o+1)*len(flat)]
			s := projb[o]
			for i, v := range flat {
				s += w[i] * v
			}
			dst[o] = s
		}
		if t%64 == 0 {
			if err := tick(); err != nil {
				return nil, nil, err
			}
		}
	}

	// optional temporal pooling, then BN affine + ELU; layout [Ch][Tp]
	S := c.Stride
	Tp := (T + S - 1) / S
	h := make([]float32, c.Ch*Tp)
	sc, sh := m.t["bnp.scale"], m.t["bnp.shift"]
	for o := 0; o < c.Ch; o++ {
		for tp := 0; tp < Tp; tp++ {
			var s float32
			for j := 0; j < S; j++ {
				if t := tp*S + j; t < T {
					s += proj[t*c.Ch+o]
				}
			}
			h[o*Tp+tp] = elu(s/float32(S)*sc[o] + sh[o])
		}
	}
	proj = nil
	tmp := make([]float32, c.Ch*Tp)
	K := c.Kernel
	for b := 0; b < c.Blocks; b++ {
		d := 1 << b
		w, bias := m.t[fmt.Sprintf("tcn%d.w", b)], m.t[fmt.Sprintf("tcn%d.b", b)]
		half := d * (K - 1) / 2
		for o := 0; o < c.Ch; o++ {
			dst := tmp[o*Tp : (o+1)*Tp]
			for t := range dst {
				dst[t] = bias[o]
			}
			for i := 0; i < c.Ch; i++ {
				src := h[i*Tp : (i+1)*Tp]
				for k := 0; k < K; k++ {
					wk := w[(o*c.Ch+i)*K+k]
					shift := k*d - half // dst[t] += wk * src[t+shift]
					lo, hi := 0, Tp
					if shift < 0 {
						lo = -shift
					} else {
						hi = Tp - shift
					}
					if lo >= hi {
						continue
					}
					s := src[lo+shift : hi+shift]
					dd := dst[lo:hi]
					for t := range dd {
						dd[t] += wk * s[t]
					}
				}
			}
			if err := tick(); err != nil {
				return nil, nil, err
			}
		}
		for i := range h {
			h[i] += elu(tmp[i])
		}
	}
	hw, hb := m.t["head.w"], m.t["head.b"]
	beat = make([]float32, T)
	down = make([]float32, T)
	for cls := 0; cls < 2; cls++ {
		dstAll := beat
		if cls == 1 {
			dstAll = down
		}
		for j := 0; j < S; j++ {
			oc := cls*S + j
			w := hw[oc*c.Ch : (oc+1)*c.Ch]
			for tp := 0; tp < Tp; tp++ {
				t := tp*S + j
				if t >= T {
					continue
				}
				s := hb[oc]
				for i := 0; i < c.Ch; i++ {
					s += w[i] * h[i*Tp+tp]
				}
				dstAll[t] = float32(1 / (1 + math.Exp(-float64(s))))
			}
		}
	}
	return beat, down, nil
}
