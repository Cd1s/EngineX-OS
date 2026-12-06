package offsetengine

import (
	"fmt"
	"strconv"
)

// Result is the offset between two timelines for one file.
type Result struct {
	Delta  int    // samples (at the file's rate): a source position t is at t - Delta in the target
	OK     bool   // false: at least one side's rule is Open or missing; Delta is meaningless
	Status Status // the weaker of the two rules' statuses
	Class  string
	Why    string
}

// Resolve computes Delta = trim(target) - trim(source) for f.
func Resolve(source, target Timeline, f Facts) Result {
	class := f.Class()
	rs, okS := source.rule(class)
	rt, okT := target.rule(class)
	res := Result{Class: class}
	switch {
	case !okS:
		res.Why = fmt.Sprintf("%s has no rule for %s", source.Name, class)
		return res
	case !okT:
		res.Why = fmt.Sprintf("%s has no rule for %s", target.Name, class)
		return res
	case rs.Status == Open:
		res.Status, res.Why = Open, fmt.Sprintf("%s: %s", source.Name, rs.Evidence)
		return res
	case rt.Status == Open:
		res.Status, res.Why = Open, fmt.Sprintf("%s: %s", target.Name, rt.Evidence)
		return res
	}
	res.OK = true
	res.Delta = trim(rt.Trim, f) - trim(rs.Trim, f)
	res.Status = Measured
	if rs.Status != Measured || rt.Status != Measured {
		res.Status = Inferred
	}
	res.Why = fmt.Sprintf("%s(%s) - %s(%s)", target.Name, rt.Status, source.Name, rs.Status)
	return res
}

// Decision is what an import applies for one file.
type Decision struct {
	Delta   int
	Applied string // "engine" (the engine's Delta), "legacy" (the caller's earlier rule)
	Result  Result
}

// RekordboxToEngine is the offset an import, a Link fill, a CDJ copy or a write-back applies to rekordbox positions
// of the file described by f. legacy is the value the caller used before this engine (compat.AudioInfo's
// RekordboxOffset). The engine only moves a file away from legacy when both timelines' rules are Measured: an Open
// or merely Inferred rule never changes what a deck already shows (no regressions while evidence is collected).
func RekordboxToEngine(f Facts, legacy int) Decision {
	r := Resolve(Rekordbox7, Engine53, f)
	d := Decision{Delta: legacy, Applied: "legacy", Result: r}
	if !r.OK {
		return d
	}
	if r.Delta == legacy || r.Status == Measured {
		d.Delta, d.Applied = r.Delta, "engine"
	}
	return d
}

// TrimOf is t's trim of f as a decimal string, or "" when t has no usable rule for f's class (open or missing).
func TrimOf(t Timeline, f Facts) string {
	r, ok := t.rule(f.Class())
	if !ok || r.Status == Open {
		return ""
	}
	return strconv.Itoa(trim(r.Trim, f))
}
