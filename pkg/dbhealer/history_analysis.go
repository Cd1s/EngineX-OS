package dbhealer

import (
	"context"
	"database/sql"
	"errors"
)

// healHistoryAnalysis gives the songs of the history the analysis that the library has of them. After thirty seconds of a song Engine copies its row
// into the history, as it is at that moment, and never looks at the copy again. A song whose analysis was not finished by then (one that comes in
// slowly while it plays, or a long one that nobody has analysed) stands in the history without BPM, key, beat grid and waveform from then on, while
// the library has them all.
//
// Only what an analysis writes is copied, and only from the row that the history's own row says it is a copy of, for the same file: cues, loops, and
// what the DJ has changed since stay as they were on that evening. The row keeps the time of its last edit (healStars says why). library is m.db
// beside the history; without such a song in the history it is not opened.
func healHistoryAnalysis(ctx context.Context, history *sql.DB, library string) (done int, err error) {
	for table, want := range map[string][]string{
		"Track":           {"isanalyzed", "bpmanalyzed", "key", "length", "path", "uri", "origintrackid", "origindatabaseuuid", "lastedittime"},
		"PerformanceData": {"trackid", "trackdata", "overviewwaveformdata", "beatdata"},
	} {
		cols, err := columns(ctx, history, table)
		if err != nil {
			return 0, err
		}
		for _, name := range want {
			if cols[name] == "" {
				return 0, nil // another version's history
			}
		}
	}
	type copied struct {
		id, origin int64
		uuid       string
		edited     sql.NullInt64
	}
	var bare []copied
	rows, err := history.QueryContext(ctx, "SELECT id,originTrackId,originDatabaseUuid,lastEditTime FROM main.Track WHERE IFNULL(isAnalyzed,0)=0 AND IFNULL(originTrackId,0)<>0 AND IFNULL(originDatabaseUuid,'')<>''")
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var c copied
		if err = rows.Scan(&c.id, &c.origin, &c.uuid, &c.edited); err != nil {
			break
		}
		bare = append(bare, c)
	}
	if err = errors.Join(err, rows.Err(), rows.Close()); err != nil || len(bare) == 0 {
		return 0, err
	}
	busyMS, err := effectiveBusyTimeoutMS(ctx)
	if err != nil {
		return 0, err
	}
	songs, err := openReadOnlyLocking(ctx, library, busyMS)
	if err != nil {
		return 0, err
	}
	defer songs.Close()
	tx, err := history.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, c := range bare {
		var length sql.NullInt64
		var path, uri sql.NullString
		if err = tx.QueryRowContext(ctx, "SELECT length,path,uri FROM main.Track WHERE id=?", c.id).Scan(&length, &path, &uri); err != nil {
			return 0, err
		}
		var bpm sql.NullFloat64
		var key sql.NullInt64
		var track, overview, beats []byte
		err = songs.QueryRowContext(ctx, `SELECT t.bpmAnalyzed,t.key,p.trackData,p.overviewWaveFormData,p.beatData FROM main.Track t JOIN main.PerformanceData p ON p.trackId=t.id
			WHERE t.originTrackId=? AND t.originDatabaseUuid=? AND t.isAnalyzed=1 AND t.length IS ? AND t.path IS ? AND t.uri IS ?
			AND length(p.trackData)>0 AND length(p.beatData)>0`, c.origin, c.uuid, length, path, uri).Scan(&bpm, &key, &track, &overview, &beats)
		if errors.Is(err, sql.ErrNoRows) {
			continue // the library has no analysis of it either, or has another song in that place
		}
		if err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE main.PerformanceData SET trackData=?,overviewWaveFormData=?,beatData=? WHERE trackId=?", track, overview, beats, c.id); err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE main.Track SET bpmAnalyzed=?,key=?,isAnalyzed=1 WHERE id=?", bpm, key, c.id); err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE main.Track SET lastEditTime=? WHERE id=?", c.edited, c.id); err != nil { // Engine's triggers have set it to now
			return 0, err
		}
		done++
	}
	if done == 0 {
		return 0, nil
	}
	return done, tx.Commit()
}
