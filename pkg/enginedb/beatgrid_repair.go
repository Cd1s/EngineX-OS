package enginedb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// Beatgrid repair (AI Beatgrid Engine, pkg/beatgrid): replace only the ADJUSTED grid of one track.
// The default grid stays byte-identical, so Engine's own grid reset brings the original back.
// Refused: locked grids, grids the DJ already edited (adjusted != default), rows whose beatData
// changed since it was audited, libraries Engine has open. Cues and loops are never touched.

var (
	ErrGridLocked     = errors.New("beatgrid is locked")
	ErrGridEdited     = errors.New("beatgrid was edited on the deck")
	ErrGridChanged    = errors.New("beatgrid changed since it was audited")
	ErrGridUnreadable = errors.New("beatgrid cannot be parsed")
	// ErrGridImported: rekordbox / bridge rows carry the DJ's rekordbox grid and are never repaired
	// (a differing adjusted grid would also read as a deck edit to the write-back, pkg/bridge).
	ErrGridImported = errors.New("beatgrid comes from rekordbox")
)

// GridAnchor is one beatgrid anchor in samples of the track's own sample rate.
type GridAnchor struct {
	SamplePos float64
	Beat      int64
}

// BeatgridRepair describes one repair.
type BeatgridRepair struct {
	TrackID int64
	// Audited is the beatData blob the audit read; the write happens only if the row still holds it.
	Audited []byte
	Anchors []GridAnchor
}

// BeatgridRepairBackupSuffix names the m.db snapshot taken before the first repair on a drive.
const BeatgridRepairBackupSuffix = ".bak.beatgrid"

// encodeAdjustedGrid rebuilds uncompressed beatData with grids[1] replaced.
func encodeAdjustedGrid(raw []byte, anchors []GridAnchor) ([]byte, error) {
	def, adj, ok := beatGrids(raw)
	if !ok || len(raw) < 17 {
		return nil, ErrGridUnreadable
	}
	if !bytes.Equal(def, adj) {
		return nil, ErrGridEdited
	}
	if len(anchors) < 2 || len(anchors) > 1<<16 {
		return nil, fmt.Errorf("beatgrid: %d anchors", len(anchors))
	}
	for i, a := range anchors {
		if math.IsNaN(a.SamplePos) || math.IsInf(a.SamplePos, 0) {
			return nil, errors.New("beatgrid: non-finite anchor")
		}
		if i > 0 && (!(a.SamplePos > anchors[i-1].SamplePos) || a.Beat <= anchors[i-1].Beat) {
			return nil, errors.New("beatgrid: anchors not increasing")
		}
	}
	var b bytes.Buffer
	b.Write(raw[:17])
	b.Write(def)
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(anchors)))
	b.Write(n[:])
	for i, a := range anchors {
		var m [24]byte
		binary.LittleEndian.PutUint64(m[0:], math.Float64bits(a.SamplePos))
		binary.LittleEndian.PutUint64(m[8:], uint64(a.Beat))
		next := uint32(0)
		if i+1 < len(anchors) {
			next = uint32(anchors[i+1].Beat - a.Beat)
		}
		binary.LittleEndian.PutUint32(m[16:], next)
		b.Write(m[:])
	}
	end := 17 + len(def) + len(adj)
	b.Write(raw[end:]) // anything Engine stores after the grids stays as it was
	return b.Bytes(), nil
}

// RepairBeatgrid applies one repair to the library on root and returns the backup path.
func RepairBeatgrid(ctx context.Context, root string, rep BeatgridRepair) (string, error) {
	dbPath := filepath.Join(root, "Engine Library", "Database2", "m.db")
	for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-journal", dbPath + "-shm", dbPath + BeatgridRepairBackupSuffix} {
		if err := safeFile(p); err != nil {
			return "", err
		}
	}
	if _, err := os.Stat(dbPath); err != nil {
		return "", err
	}
	ctx, release, err := HoldForEdit(ctx, root)
	if err != nil {
		return "", err
	}
	defer release()
	if LibraryInUse(root) {
		return "", ErrLibraryInUse
	}
	db, err := OpenLibraryRW(ctx, root, "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return "", err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	var major, minor, patch int
	if err := db.QueryRowContext(ctx, `SELECT schemaVersionMajor,schemaVersionMinor,schemaVersionPatch FROM Information LIMIT 1`).Scan(&major, &minor, &patch); err != nil || !SupportedSchema(major, minor, patch) {
		return "", fmt.Errorf("beatgrid repair: unsupported library schema")
	}
	var blob []byte
	var locked bool
	var pdbKey, thirdParty int64
	if err := db.QueryRowContext(ctx, `SELECT p.beatData, COALESCE(t.isBeatGridLocked,0), COALESCE(t.pdbImportKey,0), COALESCE(p.thirdPartySourceId,0) FROM PerformanceData p JOIN Track t ON t.id=p.trackId WHERE p.trackId=?`, rep.TrackID).Scan(&blob, &locked, &pdbKey, &thirdParty); err != nil {
		return "", err
	}
	if locked {
		return "", ErrGridLocked
	}
	if pdbKey != 0 || thirdParty != 0 {
		return "", ErrGridImported
	}
	if !bytes.Equal(blob, rep.Audited) {
		return "", ErrGridChanged
	}
	raw, err := QUncompress(blob, 8<<20)
	if err != nil {
		return "", ErrGridUnreadable
	}
	newRaw, err := encodeAdjustedGrid(raw, rep.Anchors)
	if err != nil {
		return "", err
	}
	newBlob, err := QCompress(newRaw)
	if err != nil {
		return "", err
	}
	if back, err := QUncompress(newBlob, 8<<20); err != nil || !bytes.Equal(back, newRaw) {
		return "", errors.New("beatgrid repair: compressed blob does not round-trip")
	}
	// The first repair on a drive keeps a full snapshot; later ones rely on the untouched default grid.
	backup := dbPath + BeatgridRepairBackupSuffix
	if _, err := os.Lstat(backup); errors.Is(err, os.ErrNotExist) {
		if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, backup); err != nil {
			os.Remove(backup)
			return "", fmt.Errorf("beatgrid repair: backup: %w", err)
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return backup, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE PerformanceData SET beatData=? WHERE trackId=? AND beatData=? AND (SELECT COALESCE(isBeatGridLocked,0) FROM Track WHERE id=?)=0`, newBlob, rep.TrackID, blob, rep.TrackID)
	if err != nil {
		return backup, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return backup, ErrGridChanged
	}
	if err := tx.Commit(); err != nil {
		return backup, err
	}
	var got []byte
	if err := db.QueryRowContext(ctx, `SELECT beatData FROM PerformanceData WHERE trackId=?`, rep.TrackID).Scan(&got); err != nil || !bytes.Equal(got, newBlob) {
		return backup, errors.New("beatgrid repair: read-back mismatch")
	}
	return backup, nil
}
