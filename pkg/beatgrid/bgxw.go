package beatgrid

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

const (
	bgxwMagic         = "BGXW"
	bgxwVersion       = 1
	bgxwDTypeFP32     = 0
	bgxwDTypeInt8Chan = 1
	maxBGXWCfgBytes   = 1 << 20
	maxBGXWTensors    = 4096
	maxBGXWNameLen    = 1024
	maxBGXWNDim       = 8
	maxBGXWBlocks     = 64
	maxBGXWDilation   = 4096
	diagSSMRMax       = 0.996
)

type bgxwConfig struct {
	Family    string `json:"family"`
	Size      int    `json:"size"`
	C1        int    `json:"c1"`
	C2        int    `json:"c2"`
	H         int    `json:"h"`
	NLayers   int    `json:"n_layers,omitempty"`
	Dilations []int  `json:"dilations,omitempty"`
	BNFolded  bool   `json:"bn_folded"`
	Quantize  string `json:"quantize"`
}

type bgxwTensor struct {
	dtype uint8
	shape []int
	f32   []float32 // populated for FP32 or eagerly dequantized INT8
}

type bgxwStem struct {
	c1, c2, h int
	bnInScale []float32 // [128]
	bnInBias  []float32 // [128]
	conv1W    []float32 // [c1, 12]
	conv1B    []float32 // [c1]
	conv2W    []float32 // [c2, c1, 12]
	conv2B    []float32 // [c2]
	projW     []float32 // [h, c2*4]
	projB     []float32 // [h]
}

type bgxwUniSSM struct {
	ar, ai, gamma, cr, ci []float64
	skipD                 []float32
}

type bgxwDiagBlock struct {
	h       int
	bnScale []float32 // [h]
	bnBias  []float32 // [h]
	fw      bgxwUniSSM
	bw      bgxwUniSSM
	pwWA    []float32 // [h, h] value half of pw.weight
	pwWG    []float32 // [h, h] gate half of pw.weight
	pwBA    []float32 // [h]
	pwBG    []float32 // [h]
}

type bgxwResTCNBlock struct {
	dilation   int
	w0, w1, w2 []float32 // repacked [h, h] per tap for contiguous dot products
	b          []float32 // [h]
}

type bgxwDSBlock struct {
	dilation int
	dwW      []float32 // [h, 3]
	dwB      []float32 // [h]
	pwW      []float32 // [h, h]
	pwB      []float32 // [h]
}

type bgxwModel struct {
	family   string
	size     int
	quant    string
	cfg      bgxwConfig
	stem     bgxwStem
	diagBlks []bgxwDiagBlock
	resBlks  []bgxwResTCNBlock
	dsBlks   []bgxwDSBlock
	headW0   []float32 // [h] beat logit row
	headW1   []float32 // [h] downbeat logit row
	headB0   float32
	headB1   float32
}

// loadBGXWModel parses a BeatGridX BGXW v1 binary archive (export_bgxw.py):
//
//	[4B "BGXW"][u32 ver=1][u32 flags][u32 cfgLen][u32 numTensors][cfgJSON]
//	followed by numTensors sequential records:
//	[u16 nameLen][u8 dtype][u8 ndim][name][ndim*u32 shape][u64 dataBytes][payload].
func loadBGXWModel(blob []byte) (*Model, error) {
	if len(blob) < 20 || string(blob[:4]) != bgxwMagic {
		return nil, errors.New("beatgrid: not a BGXW model")
	}
	ver := binary.LittleEndian.Uint32(blob[4:8])
	if ver != bgxwVersion {
		return nil, fmt.Errorf("beatgrid: unsupported BGXW version %d", ver)
	}
	flags := binary.LittleEndian.Uint32(blob[8:12])
	if flags & ^uint32(1) != 0 {
		return nil, fmt.Errorf("beatgrid: unsupported BGXW flags 0x%x", flags)
	}
	cfgLen := binary.LittleEndian.Uint32(blob[12:16])
	numTensors := binary.LittleEndian.Uint32(blob[16:20])
	if cfgLen == 0 || cfgLen > maxBGXWCfgBytes || uint64(cfgLen) > uint64(len(blob)-20) {
		return nil, fmt.Errorf("beatgrid: invalid BGXW config length %d", cfgLen)
	}
	if numTensors == 0 || numTensors > maxBGXWTensors {
		return nil, fmt.Errorf("beatgrid: invalid BGXW tensor count %d", numTensors)
	}

	off := 20
	var c bgxwConfig
	if err := json.Unmarshal(blob[off:off+int(cfgLen)], &c); err != nil {
		return nil, fmt.Errorf("beatgrid: BGXW config json: %w", err)
	}
	off += int(cfgLen)

	if c.C1 <= 0 || c.C1 > maxModelChannels || c.C2 <= 0 || c.C2 > maxModelChannels || c.H <= 0 || c.H > maxModelChannels || c.Size < 0 {
		return nil, fmt.Errorf("beatgrid: bad BGXW config %+v", c)
	}
	if !c.BNFolded {
		return nil, errors.New("beatgrid: BGXW requires bn_folded=true")
	}
	var wantFlags uint32
	switch c.Quantize {
	case "fp32":
		wantFlags = 0
	case "int8":
		wantFlags = 1
	default:
		return nil, fmt.Errorf("beatgrid: unsupported BGXW quantize %q", c.Quantize)
	}
	if flags != wantFlags {
		return nil, fmt.Errorf("beatgrid: BGXW flags 0x%x disagree with quantize %q", flags, c.Quantize)
	}
	switch c.Family {
	case "A", "B":
		if len(c.Dilations) == 0 || len(c.Dilations) > maxBGXWBlocks {
			return nil, fmt.Errorf("beatgrid: bad BGXW %s dilations count %d", c.Family, len(c.Dilations))
		}
		for _, d := range c.Dilations {
			if d <= 0 || d > maxBGXWDilation {
				return nil, fmt.Errorf("beatgrid: bad BGXW dilation %d", d)
			}
		}
	case "D":
		if c.NLayers <= 0 || c.NLayers > maxBGXWBlocks {
			return nil, fmt.Errorf("beatgrid: bad BGXW D n_layers %d", c.NLayers)
		}
	default:
		return nil, fmt.Errorf("beatgrid: unsupported BGXW family %q", c.Family)
	}

	initCap := int(numTensors)
	if initCap > 256 {
		initCap = 256
	}
	tensors := make(map[string]*bgxwTensor, initCap)
	var totalFloats uint64

	for ti := uint32(0); ti < numTensors; ti++ {
		if len(blob)-off < 4 {
			return nil, fmt.Errorf("beatgrid: BGXW truncated at tensor %d header", ti)
		}
		nameLen := int(binary.LittleEndian.Uint16(blob[off : off+2]))
		dtype := blob[off+2]
		ndim := int(blob[off+3])
		off += 4

		if nameLen == 0 || nameLen > maxBGXWNameLen {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %d invalid name length %d", ti, nameLen)
		}
		if dtype != bgxwDTypeFP32 && dtype != bgxwDTypeInt8Chan {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %d unsupported dtype %d", ti, dtype)
		}
		if c.Quantize == "fp32" && dtype == bgxwDTypeInt8Chan {
			return nil, fmt.Errorf("beatgrid: BGXW fp32 model cannot contain int8 tensor %d", ti)
		}
		if ndim == 0 || ndim > maxBGXWNDim {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %d invalid ndim %d", ti, ndim)
		}
		if len(blob)-off < nameLen+ndim*4+8 {
			return nil, fmt.Errorf("beatgrid: BGXW truncated at tensor %d metadata", ti)
		}
		name := string(blob[off : off+nameLen])
		off += nameLen
		if _, dup := tensors[name]; dup {
			return nil, fmt.Errorf("beatgrid: BGXW duplicate tensor %q", name)
		}

		shape := make([]int, ndim)
		for d := 0; d < ndim; d++ {
			dim := binary.LittleEndian.Uint32(blob[off : off+4])
			off += 4
			if dim == 0 || dim > maxTensorDim {
				return nil, fmt.Errorf("beatgrid: BGXW tensor %q invalid dim %d", name, dim)
			}
			shape[d] = int(dim)
		}
		cnt, ok := checkedMulCount(maxTensorFloats, shape...)
		if !ok {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %q bad shape %v", name, shape)
		}
		if uc := uint64(cnt); uc > maxTensorFloats || totalFloats > maxTensorFloats-uc {
			return nil, fmt.Errorf("beatgrid: BGXW exceeds tensor budget at %q", name)
		} else {
			totalFloats += uc
		}

		dataBytes := binary.LittleEndian.Uint64(blob[off : off+8])
		off += 8

		var wantBytes uint64
		switch dtype {
		case bgxwDTypeFP32:
			wantBytes = uint64(cnt) * 4
		case bgxwDTypeInt8Chan:
			wantBytes = uint64(shape[0])*4 + uint64(cnt)
		}
		if dataBytes != wantBytes {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %q byte mismatch (got %d, want %d)", name, dataBytes, wantBytes)
		}
		if dataBytes > uint64(len(blob)-off) {
			return nil, fmt.Errorf("beatgrid: BGXW truncated at tensor %q payload", name)
		}

		raw := blob[off : off+int(dataBytes)]
		off += int(dataBytes)

		out := make([]float32, cnt)
		switch dtype {
		case bgxwDTypeFP32:
			for i := 0; i < cnt; i++ {
				v := math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					return nil, fmt.Errorf("beatgrid: BGXW fp32 tensor %q has non-finite value at %d", name, i)
				}
				out[i] = v
			}
		case bgxwDTypeInt8Chan:
			outC := shape[0]
			if cnt%outC != 0 {
				return nil, fmt.Errorf("beatgrid: BGXW int8 tensor %q count mismatch", name)
			}
			const maxInt8Scale = math.MaxFloat32 / 128.0
			stride := cnt / outC
			q := raw[outC*4:]
			for oc := 0; oc < outC; oc++ {
				sc := math.Float32frombits(binary.LittleEndian.Uint32(raw[4*oc:]))
				if !(sc > 0) || math.IsInf(float64(sc), 0) || sc > maxInt8Scale {
					return nil, fmt.Errorf("beatgrid: BGXW int8 tensor %q invalid scale %v at channel %d", name, sc, oc)
				}
				base := oc * stride
				for k := 0; k < stride; k++ {
					out[base+k] = float32(int8(q[base+k])) * sc
				}
			}
		}
		tensors[name] = &bgxwTensor{dtype: dtype, shape: shape, f32: out}
	}
	if off != len(blob) {
		return nil, fmt.Errorf("beatgrid: BGXW trailing data (%d bytes)", len(blob)-off)
	}

	req := func(name string, allowInt8 bool, wantShape ...int) ([]float32, error) {
		t, ok := tensors[name]
		if !ok || t == nil {
			return nil, fmt.Errorf("beatgrid: BGXW missing tensor %q", name)
		}
		if !allowInt8 && t.dtype != bgxwDTypeFP32 {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %q must be fp32", name)
		}
		if len(t.shape) != len(wantShape) {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %q rank mismatch: got %v, want %v", name, t.shape, wantShape)
		}
		wantCnt := 1
		for i, d := range wantShape {
			if t.shape[i] != d {
				return nil, fmt.Errorf("beatgrid: BGXW tensor %q shape mismatch: got %v, want %v", name, t.shape, wantShape)
			}
			wantCnt *= d
		}
		if len(t.f32) != wantCnt {
			return nil, fmt.Errorf("beatgrid: BGXW tensor %q len mismatch", name)
		}
		return t.f32, nil
	}

	bm := &bgxwModel{
		family: c.Family,
		size:   c.Size,
		quant:  c.Quantize,
		cfg:    c,
	}

	// Stem
	var err error
	bm.stem = bgxwStem{c1: c.C1, c2: c.C2, h: c.H}
	if bm.stem.bnInScale, err = req("stem.bn_in.scale", false, melBins); err != nil {
		return nil, err
	}
	if bm.stem.bnInBias, err = req("stem.bn_in.bias", false, melBins); err != nil {
		return nil, err
	}
	if bm.stem.conv1W, err = req("stem.conv1.weight", true, c.C1, 1, 3, 4); err != nil {
		return nil, err
	}
	if bm.stem.conv1B, err = req("stem.conv1.bias", false, c.C1); err != nil {
		return nil, err
	}
	if bm.stem.conv2W, err = req("stem.conv2.weight", true, c.C2, c.C1, 3, 4); err != nil {
		return nil, err
	}
	if bm.stem.conv2B, err = req("stem.conv2.bias", false, c.C2); err != nil {
		return nil, err
	}
	if bm.stem.projW, err = req("stem.proj.weight", true, c.H, c.C2*4); err != nil {
		return nil, err
	}
	if bm.stem.projB, err = req("stem.proj.bias", false, c.H); err != nil {
		return nil, err
	}

	// Core
	blocksCount := c.NLayers
	switch c.Family {
	case "D":
		bm.diagBlks = make([]bgxwDiagBlock, c.NLayers)
		for i := 0; i < c.NLayers; i++ {
			pfx := fmt.Sprintf("core.blocks.%d.", i)
			bnS, err := req(pfx+"bn.scale", false, c.H)
			if err != nil {
				return nil, err
			}
			bnB, err := req(pfx+"bn.bias", false, c.H)
			if err != nil {
				return nil, err
			}
			loadDir := func(dir string) (bgxwUniSSM, error) {
				lr, err := req(pfx+dir+".logit_r", false, c.H)
				if err != nil {
					return bgxwUniSSM{}, err
				}
				th, err := req(pfx+dir+".theta", false, c.H)
				if err != nil {
					return bgxwUniSSM{}, err
				}
				cr, err := req(pfx+dir+".c_r", false, c.H)
				if err != nil {
					return bgxwUniSSM{}, err
				}
				ci, err := req(pfx+dir+".c_i", false, c.H)
				if err != nil {
					return bgxwUniSSM{}, err
				}
				sd, err := req(pfx+dir+".skip_d", false, c.H)
				if err != nil {
					return bgxwUniSSM{}, err
				}
				u := bgxwUniSSM{
					ar:    make([]float64, c.H),
					ai:    make([]float64, c.H),
					gamma: make([]float64, c.H),
					cr:    make([]float64, c.H),
					ci:    make([]float64, c.H),
					skipD: sd,
				}
				for ch := 0; ch < c.H; ch++ {
					x := float64(lr[ch])
					var sig float64
					if x >= 0 {
						sig = 1.0 / (1.0 + math.Exp(-x))
					} else {
						ex := math.Exp(x)
						sig = ex / (1.0 + ex)
					}
					r := diagSSMRMax * sig
					ang := float64(th[ch])
					u.ar[ch] = r * math.Cos(ang)
					u.ai[ch] = r * math.Sin(ang)
					omr2 := 1.0 - r*r
					if omr2 < 1e-12 {
						omr2 = 1e-12
					}
					u.gamma[ch] = math.Sqrt(omr2)
					u.cr[ch] = float64(cr[ch])
					u.ci[ch] = float64(ci[ch])
				}
				return u, nil
			}
			fw, err := loadDir("fw")
			if err != nil {
				return nil, err
			}
			bw, err := loadDir("bw")
			if err != nil {
				return nil, err
			}
			pwW, err := req(pfx+"pw.weight", true, 2*c.H, c.H)
			if err != nil {
				return nil, err
			}
			pwB, err := req(pfx+"pw.bias", false, 2*c.H)
			if err != nil {
				return nil, err
			}
			hh := c.H * c.H
			bm.diagBlks[i] = bgxwDiagBlock{
				h:       c.H,
				bnScale: bnS,
				bnBias:  bnB,
				fw:      fw,
				bw:      bw,
				pwWA:    pwW[:hh],
				pwWG:    pwW[hh : 2*hh],
				pwBA:    pwB[:c.H],
				pwBG:    pwB[c.H : 2*c.H],
			}
		}
	case "A":
		blocksCount = len(c.Dilations)
		bm.resBlks = make([]bgxwResTCNBlock, blocksCount)
		for i, d := range c.Dilations {
			w, err := req(fmt.Sprintf("core.blocks.%d.weight", i), true, c.H, c.H, 3)
			if err != nil {
				return nil, err
			}
			b, err := req(fmt.Sprintf("core.blocks.%d.bias", i), false, c.H)
			if err != nil {
				return nil, err
			}
			hh := c.H * c.H
			w0 := make([]float32, hh)
			w1 := make([]float32, hh)
			w2 := make([]float32, hh)
			for oc := 0; oc < c.H; oc++ {
				for ic := 0; ic < c.H; ic++ {
					src := (oc*c.H + ic) * 3
					dst := oc*c.H + ic
					w0[dst] = w[src]
					w1[dst] = w[src+1]
					w2[dst] = w[src+2]
				}
			}
			bm.resBlks[i] = bgxwResTCNBlock{dilation: d, w0: w0, w1: w1, w2: w2, b: b}
		}
	case "B":
		blocksCount = len(c.Dilations)
		bm.dsBlks = make([]bgxwDSBlock, blocksCount)
		for i, d := range c.Dilations {
			pfx := fmt.Sprintf("core.blocks.%d.", i)
			dwW, err := req(pfx+"dw.weight", true, c.H, 3)
			if err != nil {
				return nil, err
			}
			dwB, err := req(pfx+"dw.bias", false, c.H)
			if err != nil {
				return nil, err
			}
			pwW, err := req(pfx+"pw.weight", true, c.H, c.H)
			if err != nil {
				return nil, err
			}
			pwB, err := req(pfx+"pw.bias", false, c.H)
			if err != nil {
				return nil, err
			}
			bm.dsBlks[i] = bgxwDSBlock{dilation: d, dwW: dwW, dwB: dwB, pwW: pwW, pwB: pwB}
		}
	}

	// Head: [4, h] + [4] (channels 0=beat logit, 1=downbeat logit; 2,3=sub-frame offsets)
	headW, err := req("head.weight", true, 4, c.H)
	if err != nil {
		return nil, err
	}
	headB, err := req("head.bias", false, 4)
	if err != nil {
		return nil, err
	}
	bm.headW0 = headW[0:c.H]
	bm.headW1 = headW[c.H : 2*c.H]
	bm.headB0 = headB[0]
	bm.headB1 = headB[1]

	initActLUTs()
	return &Model{
		Cfg: ModelConfig{
			C1:     c.C1,
			C2:     c.C2,
			Ch:     c.H,
			Blocks: blocksCount,
			Kernel: 3,
			Stride: 1,
			Pool2:  2,
		},
		nMels:   melBins,
		melPool: 4,
		bgxw:    bm,
	}, nil
}

func (m *bgxwModel) forward(mel []float32, T int, tick func() error) (beat, down []float32, err error) {
	initActLUTs()
	h := m.cfg.H
	x := make([]float32, T*h)
	buf := make([]float32, T*h)

	if err := m.stem.forward(mel, T, x, tick); err != nil {
		return nil, nil, err
	}

	feat := x
	switch m.family {
	case "D":
		if err := m.forwardDiagSSM(x, buf, T, tick); err != nil {
			return nil, nil, err
		}
	case "A":
		feat, err = m.forwardResTCN(x, buf, T, tick)
		if err != nil {
			return nil, nil, err
		}
	case "B":
		if err := m.forwardDSTCN(x, buf, T, tick); err != nil {
			return nil, nil, err
		}
	default:
		return nil, nil, fmt.Errorf("beatgrid: unsupported BGXW family %q", m.family)
	}

	beat = make([]float32, T)
	down = make([]float32, T)
	w0, w1 := m.headW0, m.headW1
	b0, b1 := m.headB0, m.headB1
	for t := 0; t < T; t++ {
		row := feat[t*h : (t+1)*h]
		var s0, s1 float32
		k := 0
		for ; k+3 < h; k += 4 {
			r0, r1, r2, r3 := row[k], row[k+1], row[k+2], row[k+3]
			s0 += w0[k]*r0 + w0[k+1]*r1 + w0[k+2]*r2 + w0[k+3]*r3
			s1 += w1[k]*r0 + w1[k+1]*r1 + w1[k+2]*r2 + w1[k+3]*r3
		}
		for ; k < h; k++ {
			rk := row[k]
			s0 += w0[k] * rk
			s1 += w1[k] * rk
		}
		beat[t] = float32(1.0 / (1.0 + math.Exp(-float64(b0+s0))))
		down[t] = float32(1.0 / (1.0 + math.Exp(-float64(b1+s1))))
	}
	return beat, down, nil
}

// stem.forward computes Stem(mel[T,128]) -> dst[T,h] in 512-frame chunks (bounded <2 MB scratch).
func (s *bgxwStem) forward(x []float32, T int, dst []float32, tick func() error) error {
	const chunkSize = 512
	c1, c2, h := s.c1, s.c2, s.h
	inC := c2 * 4

	bnBuf := make([]float32, (chunkSize+4)*melBins)
	c1Stride := c1 * 32
	c1Buf := make([]float32, (chunkSize+2)*c1Stride)
	// Store 4 pooled frames together for 4-frame register-tiled proj GEMM.
	pooled4 := make([]float32, 4*inC)

	bnScale := s.bnInScale
	bnBias := s.bnInBias
	c1W := s.conv1W
	c1B := s.conv1B
	c2W := s.conv2W
	c2B := s.conv2B
	projW := s.projW
	projB := s.projB

	for t0 := 0; t0 < T; t0 += chunkSize {
		if err := tick(); err != nil {
			return err
		}
		t1 := t0 + chunkSize
		if t1 > T {
			t1 = T
		}
		c1Start := t0 - 1
		if c1Start < 0 {
			c1Start = 0
		}
		c1End := t1 + 1
		if c1End > T {
			c1End = T
		}
		bnStart := c1Start - 1
		if bnStart < 0 {
			bnStart = 0
		}
		bnEnd := c1End + 1
		if bnEnd > T {
			bnEnd = T
		}

		// Step 1: bn_in on [bnStart .. bnEnd)
		for t := bnStart; t < bnEnd; t++ {
			src := x[t*melBins : (t+1)*melBins]
			out := bnBuf[(t-bnStart)*melBins : (t-bnStart+1)*melBins]
			for m := 0; m < melBins; m += 4 {
				out[m] = src[m]*bnScale[m] + bnBias[m]
				out[m+1] = src[m+1]*bnScale[m+1] + bnBias[m+1]
				out[m+2] = src[m+2]*bnScale[m+2] + bnBias[m+2]
				out[m+3] = src[m+3]*bnScale[m+3] + bnBias[m+3]
			}
		}

		// Step 2: conv1 + GELU on [c1Start .. c1End) -> [localT, c1, 32]
		for t := c1Start; t < c1End; t++ {
			outBase := (t - c1Start) * c1Stride
			rCur := bnBuf[(t-bnStart)*melBins : (t+1-bnStart)*melBins]
			hasPrev := t > 0
			hasNext := t+1 < T
			if hasPrev && hasNext {
				rPrev := bnBuf[(t-1-bnStart)*melBins : (t-bnStart)*melBins]
				rNext := bnBuf[(t+1-bnStart)*melBins : (t+2-bnStart)*melBins]
				for oc := 0; oc < c1; oc++ {
					w := c1W[oc*12 : oc*12+12]
					w00, w01, w02, w03 := w[0], w[1], w[2], w[3]
					w10, w11, w12, w13 := w[4], w[5], w[6], w[7]
					w20, w21, w22, w23 := w[8], w[9], w[10], w[11]
					bias := c1B[oc]
					ocOut := c1Buf[outBase+oc*32 : outBase+(oc+1)*32]
					for f := 0; f < 32; f++ {
						off := f * 4
						acc := bias +
							w00*rPrev[off] + w01*rPrev[off+1] + w02*rPrev[off+2] + w03*rPrev[off+3] +
							w10*rCur[off] + w11*rCur[off+1] + w12*rCur[off+2] + w13*rCur[off+3] +
							w20*rNext[off] + w21*rNext[off+1] + w22*rNext[off+2] + w23*rNext[off+3]
						ocOut[f] = fastGelu32(acc)
					}
				}
			} else {
				var rPrev, rNext []float32
				if hasPrev {
					rPrev = bnBuf[(t-1-bnStart)*melBins : (t-bnStart)*melBins]
				}
				if hasNext {
					rNext = bnBuf[(t+1-bnStart)*melBins : (t+2-bnStart)*melBins]
				}
				for oc := 0; oc < c1; oc++ {
					w := c1W[oc*12 : oc*12+12]
					bias := c1B[oc]
					ocOut := c1Buf[outBase+oc*32 : outBase+(oc+1)*32]
					for f := 0; f < 32; f++ {
						off := f * 4
						acc := bias + w[4]*rCur[off] + w[5]*rCur[off+1] + w[6]*rCur[off+2] + w[7]*rCur[off+3]
						if rPrev != nil {
							acc += w[0]*rPrev[off] + w[1]*rPrev[off+1] + w[2]*rPrev[off+2] + w[3]*rPrev[off+3]
						}
						if rNext != nil {
							acc += w[8]*rNext[off] + w[9]*rNext[off+1] + w[10]*rNext[off+2] + w[11]*rNext[off+3]
						}
						ocOut[f] = fastGelu32(acc)
					}
				}
			}
		}

		// Step 3: conv2 + GELU + max_pool2d(1,2) + proj + GELU in 4-frame batches
		for t := t0; t < t1; t += 4 {
			nb := t1 - t
			if nb > 4 {
				nb = 4
			}
			for bi := 0; bi < nb; bi++ {
				tt := t + bi
				pCur := c1Buf[(tt-c1Start)*c1Stride : (tt+1-c1Start)*c1Stride]
				hasPrev := tt > 0
				hasNext := tt+1 < T
				pooled := pooled4[bi*inC : (bi+1)*inC]

				if hasPrev && hasNext {
					pPrev := c1Buf[(tt-1-c1Start)*c1Stride : (tt-c1Start)*c1Stride]
					pNext := c1Buf[(tt+1-c1Start)*c1Stride : (tt+2-c1Start)*c1Stride]
					for oc := 0; oc < c2; oc++ {
						bj := c2B[oc]
						r0, r1, r2, r3, r4, r5, r6, r7 := bj, bj, bj, bj, bj, bj, bj, bj
						wb := oc * c1 * 12
						for ic := 0; ic < c1; ic++ {
							icOff := ic * 32
							pv := pPrev[icOff : icOff+32]
							cv := pCur[icOff : icOff+32]
							nv := pNext[icOff : icOff+32]
							w := c2W[wb+ic*12 : wb+(ic+1)*12]
							_ = pv[31]
							_ = cv[31]
							_ = nv[31]
							w0, w1, w2, w3 := w[0], w[1], w[2], w[3]
							w4, w5, w6, w7 := w[4], w[5], w[6], w[7]
							w8, w9, w10, w11 := w[8], w[9], w[10], w[11]
							r0 += w0*pv[0] + w1*pv[1] + w2*pv[2] + w3*pv[3] + w4*cv[0] + w5*cv[1] + w6*cv[2] + w7*cv[3] + w8*nv[0] + w9*nv[1] + w10*nv[2] + w11*nv[3]
							r1 += w0*pv[4] + w1*pv[5] + w2*pv[6] + w3*pv[7] + w4*cv[4] + w5*cv[5] + w6*cv[6] + w7*cv[7] + w8*nv[4] + w9*nv[5] + w10*nv[6] + w11*nv[7]
							r2 += w0*pv[8] + w1*pv[9] + w2*pv[10] + w3*pv[11] + w4*cv[8] + w5*cv[9] + w6*cv[10] + w7*cv[11] + w8*nv[8] + w9*nv[9] + w10*nv[10] + w11*nv[11]
							r3 += w0*pv[12] + w1*pv[13] + w2*pv[14] + w3*pv[15] + w4*cv[12] + w5*cv[13] + w6*cv[14] + w7*cv[15] + w8*nv[12] + w9*nv[13] + w10*nv[14] + w11*nv[15]
							r4 += w0*pv[16] + w1*pv[17] + w2*pv[18] + w3*pv[19] + w4*cv[16] + w5*cv[17] + w6*cv[18] + w7*cv[19] + w8*nv[16] + w9*nv[17] + w10*nv[18] + w11*nv[19]
							r5 += w0*pv[20] + w1*pv[21] + w2*pv[22] + w3*pv[23] + w4*cv[20] + w5*cv[21] + w6*cv[22] + w7*cv[23] + w8*nv[20] + w9*nv[21] + w10*nv[22] + w11*nv[23]
							r6 += w0*pv[24] + w1*pv[25] + w2*pv[26] + w3*pv[27] + w4*cv[24] + w5*cv[25] + w6*cv[26] + w7*cv[27] + w8*nv[24] + w9*nv[25] + w10*nv[26] + w11*nv[27]
							r7 += w0*pv[28] + w1*pv[29] + w2*pv[30] + w3*pv[31] + w4*cv[28] + w5*cv[29] + w6*cv[30] + w7*cv[31] + w8*nv[28] + w9*nv[29] + w10*nv[30] + w11*nv[31]
						}
						outP := pooled[oc*4 : (oc+1)*4]
						a0, b0 := fastGelu32(r0), fastGelu32(r1)
						if b0 > a0 {
							a0 = b0
						}
						outP[0] = a0
						a1, b1 := fastGelu32(r2), fastGelu32(r3)
						if b1 > a1 {
							a1 = b1
						}
						outP[1] = a1
						a2, b2 := fastGelu32(r4), fastGelu32(r5)
						if b2 > a2 {
							a2 = b2
						}
						outP[2] = a2
						a3, b3 := fastGelu32(r6), fastGelu32(r7)
						if b3 > a3 {
							a3 = b3
						}
						outP[3] = a3
					}
				} else {
					var pPrev, pNext []float32
					if hasPrev {
						pPrev = c1Buf[(tt-1-c1Start)*c1Stride : (tt-c1Start)*c1Stride]
					}
					if hasNext {
						pNext = c1Buf[(tt+1-c1Start)*c1Stride : (tt+2-c1Start)*c1Stride]
					}
					for oc := 0; oc < c2; oc++ {
						bj := c2B[oc]
						r := [8]float32{bj, bj, bj, bj, bj, bj, bj, bj}
						wb := oc * c1 * 12
						for ic := 0; ic < c1; ic++ {
							icOff := ic * 32
							curIc := pCur[icOff : icOff+32]
							w := c2W[wb+ic*12 : wb+(ic+1)*12]
							for f := 0; f < 8; f++ {
								off := f * 4
								r[f] += w[4]*curIc[off] + w[5]*curIc[off+1] + w[6]*curIc[off+2] + w[7]*curIc[off+3]
							}
							if pPrev != nil {
								prevIc := pPrev[icOff : icOff+32]
								for f := 0; f < 8; f++ {
									off := f * 4
									r[f] += w[0]*prevIc[off] + w[1]*prevIc[off+1] + w[2]*prevIc[off+2] + w[3]*prevIc[off+3]
								}
							}
							if pNext != nil {
								nextIc := pNext[icOff : icOff+32]
								for f := 0; f < 8; f++ {
									off := f * 4
									r[f] += w[8]*nextIc[off] + w[9]*nextIc[off+1] + w[10]*nextIc[off+2] + w[11]*nextIc[off+3]
								}
							}
						}
						outP := pooled[oc*4 : (oc+1)*4]
						for p := 0; p < 4; p++ {
							a := fastGelu32(r[2*p])
							b := fastGelu32(r[2*p+1])
							if b > a {
								a = b
							}
							outP[p] = a
						}
					}
				}
			}

			// 4-frame register-tiled proj + GELU
			if nb == 4 {
				p0 := pooled4[0:inC]
				p1 := pooled4[inC : 2*inC]
				p2 := pooled4[2*inC : 3*inC]
				p3 := pooled4[3*inC : 4*inC]
				d0 := dst[(t+0)*h : (t+1)*h]
				d1 := dst[(t+1)*h : (t+2)*h]
				d2 := dst[(t+2)*h : (t+3)*h]
				d3 := dst[(t+3)*h : (t+4)*h]
				for o := 0; o < h; o++ {
					wRow := projW[o*inC : (o+1)*inC]
					bo := projB[o]
					s0, s1, s2, s3 := bo, bo, bo, bo
					for k := 0; k < inC; k += 4 {
						w0, w1, w2, w3 := wRow[k], wRow[k+1], wRow[k+2], wRow[k+3]
						s0 += w0*p0[k] + w1*p0[k+1] + w2*p0[k+2] + w3*p0[k+3]
						s1 += w0*p1[k] + w1*p1[k+1] + w2*p1[k+2] + w3*p1[k+3]
						s2 += w0*p2[k] + w1*p2[k+1] + w2*p2[k+2] + w3*p2[k+3]
						s3 += w0*p3[k] + w1*p3[k+1] + w2*p3[k+2] + w3*p3[k+3]
					}
					d0[o] = fastGelu32(s0)
					d1[o] = fastGelu32(s1)
					d2[o] = fastGelu32(s2)
					d3[o] = fastGelu32(s3)
				}
			} else {
				for bi := 0; bi < nb; bi++ {
					p := pooled4[bi*inC : (bi+1)*inC]
					dRow := dst[(t+bi)*h : (t+bi+1)*h]
					for o := 0; o < h; o++ {
						wRow := projW[o*inC : (o+1)*inC]
						s := projB[o]
						for k := 0; k < inC; k += 4 {
							s += wRow[k]*p[k] + wRow[k+1]*p[k+1] + wRow[k+2]*p[k+2] + wRow[k+3]*p[k+3]
						}
						dRow[o] = fastGelu32(s)
					}
				}
			}
		}
	}
	return nil
}

// forwardDiagSSM runs bidirectional FP64 diagonal SSM with sequential L1-friendly channel traversal
// (zero strided cache misses, zero loop-carried stalls) and 4-frame register-tiled GLU pointwise GEMM.
func (m *bgxwModel) forwardDiagSSM(x, buf []float32, T int, tick func() error) error {
	h := m.cfg.H
	sr := make([]float64, h)
	si := make([]float64, h)

	for bi := range m.diagBlks {
		blk := &m.diagBlks[bi]
		bnS := blk.bnScale
		bnB := blk.bnBias
		fw := &blk.fw
		bw := &blk.bw

		// 1. Forward FP64 recurrence (sequential [T, h], 4 channels unrolled for ILP)
		for ch := 0; ch < h; ch++ {
			sr[ch] = 0
			si[ch] = 0
		}
		far, fai, fgam, fcr, fci, fskip := fw.ar, fw.ai, fw.gamma, fw.cr, fw.ci, fw.skipD
		for t := 0; t < T; t++ {
			if t&255 == 0 {
				if err := tick(); err != nil {
					return err
				}
			}
			xRow := x[t*h : (t+1)*h]
			bRow := buf[t*h : (t+1)*h]
			ch := 0
			for ; ch+3 < h; ch += 4 {
				u0 := xRow[ch]*bnS[ch] + bnB[ch]
				u1 := xRow[ch+1]*bnS[ch+1] + bnB[ch+1]
				u2 := xRow[ch+2]*bnS[ch+2] + bnB[ch+2]
				u3 := xRow[ch+3]*bnS[ch+3] + bnB[ch+3]

				sr0, si0 := sr[ch], si[ch]
				sr1, si1 := sr[ch+1], si[ch+1]
				sr2, si2 := sr[ch+2], si[ch+2]
				sr3, si3 := sr[ch+3], si[ch+3]

				nsr0 := far[ch]*sr0 - fai[ch]*si0 + fgam[ch]*float64(u0)
				nsi0 := fai[ch]*sr0 + far[ch]*si0
				nsr1 := far[ch+1]*sr1 - fai[ch+1]*si1 + fgam[ch+1]*float64(u1)
				nsi1 := fai[ch+1]*sr1 + far[ch+1]*si1
				nsr2 := far[ch+2]*sr2 - fai[ch+2]*si2 + fgam[ch+2]*float64(u2)
				nsi2 := fai[ch+2]*sr2 + far[ch+2]*si2
				nsr3 := far[ch+3]*sr3 - fai[ch+3]*si3 + fgam[ch+3]*float64(u3)
				nsi3 := fai[ch+3]*sr3 + far[ch+3]*si3

				sr[ch], si[ch] = nsr0, nsi0
				sr[ch+1], si[ch+1] = nsr1, nsi1
				sr[ch+2], si[ch+2] = nsr2, nsi2
				sr[ch+3], si[ch+3] = nsr3, nsi3

				bRow[ch] = float32(fcr[ch]*nsr0-fci[ch]*nsi0) + fskip[ch]*u0
				bRow[ch+1] = float32(fcr[ch+1]*nsr1-fci[ch+1]*nsi1) + fskip[ch+1]*u1
				bRow[ch+2] = float32(fcr[ch+2]*nsr2-fci[ch+2]*nsi2) + fskip[ch+2]*u2
				bRow[ch+3] = float32(fcr[ch+3]*nsr3-fci[ch+3]*nsi3) + fskip[ch+3]*u3
			}
			for ; ch < h; ch++ {
				uf := xRow[ch]*bnS[ch] + bnB[ch]
				sr0, si0 := sr[ch], si[ch]
				nsr := far[ch]*sr0 - fai[ch]*si0 + fgam[ch]*float64(uf)
				nsi := fai[ch]*sr0 + far[ch]*si0
				sr[ch], si[ch] = nsr, nsi
				bRow[ch] = float32(fcr[ch]*nsr-fci[ch]*nsi) + fskip[ch]*uf
			}
		}

		// 2. Backward FP64 recurrence + GELU(y_fw + y_bw) written sequentially into buf
		for ch := 0; ch < h; ch++ {
			sr[ch] = 0
			si[ch] = 0
		}
		bar, bai, bgam, bcr, bci, bskip := bw.ar, bw.ai, bw.gamma, bw.cr, bw.ci, bw.skipD
		for t := T - 1; t >= 0; t-- {
			if t&255 == 0 {
				if err := tick(); err != nil {
					return err
				}
			}
			xRow := x[t*h : (t+1)*h]
			bRow := buf[t*h : (t+1)*h]
			ch := 0
			for ; ch+3 < h; ch += 4 {
				u0 := xRow[ch]*bnS[ch] + bnB[ch]
				u1 := xRow[ch+1]*bnS[ch+1] + bnB[ch+1]
				u2 := xRow[ch+2]*bnS[ch+2] + bnB[ch+2]
				u3 := xRow[ch+3]*bnS[ch+3] + bnB[ch+3]

				sr0, si0 := sr[ch], si[ch]
				sr1, si1 := sr[ch+1], si[ch+1]
				sr2, si2 := sr[ch+2], si[ch+2]
				sr3, si3 := sr[ch+3], si[ch+3]

				nsr0 := bar[ch]*sr0 - bai[ch]*si0 + bgam[ch]*float64(u0)
				nsi0 := bai[ch]*sr0 + bar[ch]*si0
				nsr1 := bar[ch+1]*sr1 - bai[ch+1]*si1 + bgam[ch+1]*float64(u1)
				nsi1 := bai[ch+1]*sr1 + bar[ch+1]*si1
				nsr2 := bar[ch+2]*sr2 - bai[ch+2]*si2 + bgam[ch+2]*float64(u2)
				nsi2 := bai[ch+2]*sr2 + bar[ch+2]*si2
				nsr3 := bar[ch+3]*sr3 - bai[ch+3]*si3 + bgam[ch+3]*float64(u3)
				nsi3 := bai[ch+3]*sr3 + bar[ch+3]*si3

				sr[ch], si[ch] = nsr0, nsi0
				sr[ch+1], si[ch+1] = nsr1, nsi1
				sr[ch+2], si[ch+2] = nsr2, nsi2
				sr[ch+3], si[ch+3] = nsr3, nsi3

				y0 := float32(bcr[ch]*nsr0-bci[ch]*nsi0) + bskip[ch]*u0
				y1 := float32(bcr[ch+1]*nsr1-bci[ch+1]*nsi1) + bskip[ch+1]*u1
				y2 := float32(bcr[ch+2]*nsr2-bci[ch+2]*nsi2) + bskip[ch+2]*u2
				y3 := float32(bcr[ch+3]*nsr3-bci[ch+3]*nsi3) + bskip[ch+3]*u3

				bRow[ch] = fastGelu32(bRow[ch] + y0)
				bRow[ch+1] = fastGelu32(bRow[ch+1] + y1)
				bRow[ch+2] = fastGelu32(bRow[ch+2] + y2)
				bRow[ch+3] = fastGelu32(bRow[ch+3] + y3)
			}
			for ; ch < h; ch++ {
				uf := xRow[ch]*bnS[ch] + bnB[ch]
				sr0, si0 := sr[ch], si[ch]
				nsr := bar[ch]*sr0 - bai[ch]*si0 + bgam[ch]*float64(uf)
				nsi := bai[ch]*sr0 + bar[ch]*si0
				sr[ch], si[ch] = nsr, nsi
				yBw := float32(bcr[ch]*nsr-bci[ch]*nsi) + bskip[ch]*uf
				bRow[ch] = fastGelu32(bRow[ch] + yBw)
			}
		}

		// 3. Pointwise Conv1d(h -> 2*h) + GLU + residual into x
		// L1-tiled in 64-frame blocks with ch outer so weight rows (wa, wg) stay L1-resident across 64 frames.
		pwWA, pwWG := blk.pwWA, blk.pwWG
		pwBA, pwBG := blk.pwBA, blk.pwBG
		const pwTile = 64
		for t0 := 0; t0 < T; t0 += pwTile {
			if t0&255 == 0 {
				if err := tick(); err != nil {
					return err
				}
			}
			t1 := t0 + pwTile
			if t1 > T {
				t1 = T
			}
			for ch := 0; ch < h; ch++ {
				wa := pwWA[ch*h : (ch+1)*h]
				wg := pwWG[ch*h : (ch+1)*h]
				_ = wa[h-1]
				_ = wg[h-1]
				ba, bg := pwBA[ch], pwBG[ch]
				t := t0
				for ; t+3 < t1; t += 4 {
					y0 := buf[(t+0)*h : (t+1)*h]
					y1 := buf[(t+1)*h : (t+2)*h]
					y2 := buf[(t+2)*h : (t+3)*h]
					y3 := buf[(t+3)*h : (t+4)*h]
					_ = y0[h-1]
					_ = y1[h-1]
					_ = y2[h-1]
					_ = y3[h-1]
					a0, a1, a2, a3 := ba, ba, ba, ba
					g0, g1, g2, g3 := bg, bg, bg, bg
					k := 0
					for ; k+3 < h; k += 4 {
						wa0, wa1, wa2, wa3 := wa[k], wa[k+1], wa[k+2], wa[k+3]
						wg0, wg1, wg2, wg3 := wg[k], wg[k+1], wg[k+2], wg[k+3]

						v00, v01, v02, v03 := y0[k], y0[k+1], y0[k+2], y0[k+3]
						a0 += wa0*v00 + wa1*v01 + wa2*v02 + wa3*v03
						g0 += wg0*v00 + wg1*v01 + wg2*v02 + wg3*v03

						v10, v11, v12, v13 := y1[k], y1[k+1], y1[k+2], y1[k+3]
						a1 += wa0*v10 + wa1*v11 + wa2*v12 + wa3*v13
						g1 += wg0*v10 + wg1*v11 + wg2*v12 + wg3*v13

						v20, v21, v22, v23 := y2[k], y2[k+1], y2[k+2], y2[k+3]
						a2 += wa0*v20 + wa1*v21 + wa2*v22 + wa3*v23
						g2 += wg0*v20 + wg1*v21 + wg2*v22 + wg3*v23

						v30, v31, v32, v33 := y3[k], y3[k+1], y3[k+2], y3[k+3]
						a3 += wa0*v30 + wa1*v31 + wa2*v32 + wa3*v33
						g3 += wg0*v30 + wg1*v31 + wg2*v32 + wg3*v33
					}
					for ; k < h; k++ {
						wak, wgk := wa[k], wg[k]
						a0 += wak * y0[k]
						g0 += wgk * y0[k]
						a1 += wak * y1[k]
						g1 += wgk * y1[k]
						a2 += wak * y2[k]
						g2 += wgk * y2[k]
						a3 += wak * y3[k]
						g3 += wgk * y3[k]
					}
					x[(t+0)*h+ch] += a0 * fastSigmoid32(g0)
					x[(t+1)*h+ch] += a1 * fastSigmoid32(g1)
					x[(t+2)*h+ch] += a2 * fastSigmoid32(g2)
					x[(t+3)*h+ch] += a3 * fastSigmoid32(g3)
				}
				for ; t < t1; t++ {
					yRow := buf[t*h : (t+1)*h]
					a, g := ba, bg
					for k := 0; k < h; k++ {
						yk := yRow[k]
						a += wa[k] * yk
						g += wg[k] * yk
					}
					x[t*h+ch] += a * fastSigmoid32(g)
				}
			}
		}
	}
	return nil
}

func dot4F32(a, b []float32) float32 {
	var s float32
	n := len(a)
	i := 0
	for ; i+3 < n; i += 4 {
		s += a[i]*b[i] + a[i+1]*b[i+1] + a[i+2]*b[i+2] + a[i+3]*b[i+3]
	}
	for ; i < n; i++ {
		s += a[i] * b[i]
	}
	return s
}

func (m *bgxwModel) forwardResTCN(x, buf []float32, T int, tick func() error) ([]float32, error) {
	h := m.cfg.H
	cur, nxt := x, buf
	for bi := range m.resBlks {
		blk := &m.resBlks[bi]
		d := blk.dilation
		w0, w1, w2, b := blk.w0, blk.w1, blk.w2, blk.b
		for t := 0; t < T; t++ {
			if t&255 == 0 {
				if err := tick(); err != nil {
					return nil, err
				}
			}
			x1 := cur[t*h : (t+1)*h]
			var x0, x2 []float32
			if t >= d {
				x0 = cur[(t-d)*h : (t-d+1)*h]
			}
			if t+d < T {
				x2 = cur[(t+d)*h : (t+d+1)*h]
			}
			out := nxt[t*h : (t+1)*h]
			if x0 != nil && x2 != nil {
				for o := 0; o < h; o++ {
					row := o * h
					s := b[o] + dot4F32(w0[row:row+h], x0) + dot4F32(w1[row:row+h], x1) + dot4F32(w2[row:row+h], x2)
					out[o] = x1[o] + fastGelu32(s)
				}
			} else {
				for o := 0; o < h; o++ {
					row := o * h
					s := b[o] + dot4F32(w1[row:row+h], x1)
					if x0 != nil {
						s += dot4F32(w0[row:row+h], x0)
					}
					if x2 != nil {
						s += dot4F32(w2[row:row+h], x2)
					}
					out[o] = x1[o] + fastGelu32(s)
				}
			}
		}
		cur, nxt = nxt, cur
	}
	return cur, nil
}

func (m *bgxwModel) forwardDSTCN(x, buf []float32, T int, tick func() error) error {
	h := m.cfg.H
	for bi := range m.dsBlks {
		blk := &m.dsBlks[bi]
		d := blk.dilation
		dwW, dwB := blk.dwW, blk.dwB
		pwW, pwB := blk.pwW, blk.pwB
		for t := 0; t < T; t++ {
			if t&255 == 0 {
				if err := tick(); err != nil {
					return err
				}
			}
			var prev, next []float32
			if t >= d {
				prev = x[(t-d)*h : (t-d+1)*h]
			}
			cur := x[t*h : (t+1)*h]
			if t+d < T {
				next = x[(t+d)*h : (t+d+1)*h]
			}
			mid := buf[t*h : (t+1)*h]
			if prev != nil && next != nil {
				for ch := 0; ch < h; ch++ {
					w := dwW[ch*3 : ch*3+3]
					mid[ch] = fastGelu32(dwB[ch] + w[0]*prev[ch] + w[1]*cur[ch] + w[2]*next[ch])
				}
			} else {
				for ch := 0; ch < h; ch++ {
					w := dwW[ch*3 : ch*3+3]
					s := dwB[ch] + w[1]*cur[ch]
					if prev != nil {
						s += w[0] * prev[ch]
					}
					if next != nil {
						s += w[2] * next[ch]
					}
					mid[ch] = fastGelu32(s)
				}
			}
		}
		t := 0
		for ; t+3 < T; t += 4 {
			if t&255 == 0 {
				if err := tick(); err != nil {
					return err
				}
			}
			m0 := buf[(t+0)*h : (t+1)*h]
			m1 := buf[(t+1)*h : (t+2)*h]
			m2 := buf[(t+2)*h : (t+3)*h]
			m3 := buf[(t+3)*h : (t+4)*h]
			x0 := x[(t+0)*h : (t+1)*h]
			x1 := x[(t+1)*h : (t+2)*h]
			x2 := x[(t+2)*h : (t+3)*h]
			x3 := x[(t+3)*h : (t+4)*h]
			for o := 0; o < h; o++ {
				wRow := pwW[o*h : (o+1)*h]
				bo := pwB[o]
				s0, s1, s2, s3 := bo, bo, bo, bo
				k := 0
				for ; k+3 < h; k += 4 {
					w0, w1, w2, w3 := wRow[k], wRow[k+1], wRow[k+2], wRow[k+3]
					s0 += w0*m0[k] + w1*m0[k+1] + w2*m0[k+2] + w3*m0[k+3]
					s1 += w0*m1[k] + w1*m1[k+1] + w2*m1[k+2] + w3*m1[k+3]
					s2 += w0*m2[k] + w1*m2[k+1] + w2*m2[k+2] + w3*m2[k+3]
					s3 += w0*m3[k] + w1*m3[k+1] + w2*m3[k+2] + w3*m3[k+3]
				}
				for ; k < h; k++ {
					wk := wRow[k]
					s0 += wk * m0[k]
					s1 += wk * m1[k]
					s2 += wk * m2[k]
					s3 += wk * m3[k]
				}
				x0[o] += fastGelu32(s0)
				x1[o] += fastGelu32(s1)
				x2[o] += fastGelu32(s2)
				x3[o] += fastGelu32(s3)
			}
		}
		for ; t < T; t++ {
			mid := buf[t*h : (t+1)*h]
			xRow := x[t*h : (t+1)*h]
			for o := 0; o < h; o++ {
				wRow := pwW[o*h : (o+1)*h]
				xRow[o] += fastGelu32(pwB[o] + dot4F32(wRow, mid))
			}
		}
	}
	return nil
}
