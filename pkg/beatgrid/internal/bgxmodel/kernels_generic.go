//go:build !arm && !arm64

package bgxmodel

func sgemmPackedFast(a []float32, m, lda int, wPacked []float32, nPad, kPad int, c []float32, ldc int) {
	sgemmPackedScalar(a, m, lda, wPacked, nPad, kPad, c, ldc)
}

func diagSSMPassFast(x, buf, params, state []float32, T, hPad int, backward bool) {
	diagSSMPassScalar(x, buf, params, state, T, hPad, backward)
}

func geluInplaceFast(x []float32, n int) {
	geluInplaceScalar(x, n)
}

func addBiasGeluRowsFast(data, bias []float32, rows, cols, stride int) {
	addBiasGeluRowsScalar(data, bias, rows, cols, stride)
}

func gluResidualRowFast(x, oA, oG, bA, bG []float32, h int) {
	gluResidualRowScalar(x, oA, oG, bA, bG, h)
}
