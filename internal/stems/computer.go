package stems

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Stems that a computer made for a drive that was plugged into it (tools/stems/drive_stems.py, #576) lie in OursDir. What made them stands
// beside them, one line for each song: "<unix time>\t<size>\t<engine>\t<model>\t<file name>". The last line of a name counts; a line that was
// cut off counts for nothing. Two computers that shared a library's songs leave a file each.
const (
	computerMadePrefix = "made"
	computerMadeSuffix = ".tsv"
	maxComputerMade    = 8 << 20
)

// computerReceipts are the receipts that a computer left in dir (a library's OursDir), by lower-cased file name.
func computerReceipts(dir string, entries []fs.DirEntry) map[string]RenderReceipt {
	out := map[string]RenderReceipt{}
	for _, e := range entries {
		if n := e.Name(); !e.Type().IsRegular() || !strings.HasPrefix(n, computerMadePrefix) || !strings.HasSuffix(n, computerMadeSuffix) {
			continue
		}
		f, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(f, maxComputerMade))
		f.Close()
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(b)) {
			v := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
			if len(v) != 5 || !strings.HasSuffix(line, "\n") || !IsSafeStemFilename(v[4]) {
				continue
			}
			at, err1 := strconv.ParseInt(v[0], 10, 64)
			size, err2 := strconv.ParseInt(v[1], 10, 64)
			key := strings.ToLower(v[4])
			if err1 != nil || err2 != nil || at <= 0 || size <= 0 || at < out[key].CompletedAt {
				continue
			}
			out[key] = RenderReceipt{Identifier: strings.TrimSuffix(v[4], filepath.Ext(v[4])), Engine: v[2], Model: v[3], Target: "computer", CompletedAt: at, FileSize: size}
		}
	}
	return out
}
