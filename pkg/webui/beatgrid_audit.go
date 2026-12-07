package webui

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
	"github.com/Cd1s/EngineX-OS/pkg/beatgrid"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/resourceguard"
)

// Beatgrid audit and repair (AI beatgrid engine). The audit reads the drive's library and the track's
// audio, runs the engine at idle priority and compares; it never writes. A repair replaces only the
// adjusted grid (Engine's grid reset restores the original), only for a lossless file whose grid is not
// locked, not edited on the deck and not from rekordbox, and only with the grid the last audit of that
// exact row proposed. While Engine has the library open the repair waits in the drive's pending edits.

// beatgridRepairable lists the file types whose decoded sample positions match Engine's exactly.
// MP3/M4A decoders differ in encoder-delay handling (#246), so those are audit-only for now.
var beatgridRepairable = map[string]bool{"wav": true, "wave": true, "flac": true, "aif": true, "aiff": true}

type beatgridAuditResp struct {
	TrackID     int64   `json:"trackId"`
	FileType    string  `json:"fileType"`
	Verdict     string  `json:"verdict"`
	Detail      string  `json:"detail"`
	ExistingBPM float64 `json:"existingBpm"`
	EngineBPM   float64 `json:"engineBpm"`
	EngineMode  string  `json:"engineMode"`
	TempoRatio  float64 `json:"tempoRatio"`
	PhaseMS     float64 `json:"phaseMs"`
	DriftMS     float64 `json:"driftMs"`
	BarShift    int     `json:"barShift"`
	Hold        float64 `json:"hold"`
	Repairable  bool    `json:"repairable"`
	Reason      string  `json:"reason,omitempty"`
}

type beatgridProposal struct {
	sha     string
	anchors []enginedb.GridAnchor
}

var beatgridProposals sync.Map // drive + "/" + trackID -> beatgridProposal

func (s *Server) beatgridTarget(r *http.Request) (string, int64, error) {
	drive := strings.TrimSpace(r.URL.Query().Get("drive"))
	if drive == "" || drive == "." || drive == ".." || strings.ContainsAny(drive, `/\`) {
		return "", 0, errors.New("invalid drive name")
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("track"), 10, 64)
	if err != nil || id <= 0 {
		return "", 0, errors.New("invalid track id")
	}
	target := filepath.Join(s.mediaRoot(), drive)
	if st, err := os.Lstat(target); err != nil || !st.IsDir() {
		return "", 0, errors.New("drive not found")
	}
	return target, id, nil
}

func (s *Server) beatgridGuard() *resourceguard.Guard {
	if s.jobs != nil && s.jobs.p.Guard != nil {
		return s.jobs.p.Guard
	}
	return resourceguard.New(resourceguard.DefaultConfig())
}

func (s *Server) handleBeatgridAudit(w http.ResponseWriter, r *http.Request) {
	target, id, err := s.beatgridTarget(r)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	row, err := enginedb.ReadBeatgridRow(r.Context(), target, id)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	resp := beatgridAuditResp{TrackID: id, FileType: strings.ToLower(row.FileType)}
	if len(row.Adjusted) < 2 || !(row.SampleRate > 0) {
		resp.Verdict, resp.Detail = beatgrid.VerdictUnknown, "track has no beatgrid yet"
		respond(w, resp)
		return
	}
	var res *beatgrid.Result
	var dur float64
	err = s.beatgridGuard().Run(r.Context(), func(t *resourceguard.Throttle) error {
		a, err := analyzer.DecodeFile(row.AudioPath)
		if err != nil {
			return err
		}
		dur = a.Duration()
		res, err = beatgrid.Analyze(a.Samples, a.SampleRate, beatgrid.Options{Tick: t.Tick})
		if errors.Is(err, beatgrid.ErrNoGrid) {
			return nil
		}
		return err
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	existing := make([]beatgrid.Marker, len(row.Adjusted))
	for i, a := range row.Adjusted {
		existing[i] = beatgrid.Marker{Time: a.SamplePos / row.SampleRate, Beat: a.Beat}
	}
	var g beatgrid.Grid
	if res != nil {
		g = res.Grid
	}
	au := beatgrid.AuditGrid(existing, g, dur)
	resp.Verdict, resp.Detail = au.Verdict, au.Detail
	resp.EngineBPM, resp.EngineMode = g.BPM, g.Mode
	resp.TempoRatio, resp.PhaseMS, resp.DriftMS, resp.BarShift, resp.Hold = au.TempoRatio, au.PhaseMS, au.DriftMS, au.BarShift, au.Hold
	if len(existing) >= 2 {
		a, b := existing[0], existing[len(existing)-1]
		if b.Time > a.Time {
			resp.ExistingBPM = 60 * float64(b.Beat-a.Beat) / (b.Time - a.Time)
		}
	}
	key := filepath.Base(target) + "/" + strconv.FormatInt(id, 10)
	beatgridProposals.Delete(key)
	switch {
	case au.Proposed == nil:
		resp.Reason = "no repair proposed"
	case row.Locked:
		resp.Reason = "grid is locked"
	case row.Imported:
		resp.Reason = "grid comes from rekordbox"
	case row.Edited:
		resp.Reason = "grid was edited on the deck"
	case !beatgridRepairable[resp.FileType]:
		resp.Reason = "audit only for " + resp.FileType + " (decoder offset not verified)"
	default:
		anchors := make([]enginedb.GridAnchor, len(au.Proposed))
		for i, m := range au.Proposed {
			anchors[i] = enginedb.GridAnchor{SamplePos: m.Time * row.SampleRate, Beat: m.Beat}
		}
		beatgridProposals.Store(key, beatgridProposal{sha: enginedb.BeatDataSHA256(row.BeatData), anchors: anchors})
		resp.Repairable = true
	}
	respond(w, resp)
}

func (s *Server) handleBeatgridRepair(w http.ResponseWriter, r *http.Request) {
	target, id, err := s.beatgridTarget(r)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	key := filepath.Base(target) + "/" + strconv.FormatInt(id, 10)
	v, ok := beatgridProposals.Load(key)
	if !ok {
		fail(w, http.StatusConflict, errors.New("audit the track first"))
		return
	}
	prop := v.(beatgridProposal)
	row, err := enginedb.ReadBeatgridRow(r.Context(), target, id)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	if enginedb.BeatDataSHA256(row.BeatData) != prop.sha {
		beatgridProposals.Delete(key)
		fail(w, http.StatusConflict, enginedb.ErrGridChanged)
		return
	}
	_, err = enginedb.RepairBeatgrid(r.Context(), target, enginedb.BeatgridRepair{TrackID: id, Audited: row.BeatData, Anchors: prop.anchors})
	state := "applied"
	if errors.Is(err, enginedb.ErrLibraryInUse) {
		err = enginedb.QueueBeatgridRepair(r.Context(), target, row.BeatData, id, prop.anchors)
		state = "queued until the drive is mounted again"
	}
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	beatgridProposals.Delete(key)
	respond(w, map[string]any{"trackId": id, "state": state})
}
