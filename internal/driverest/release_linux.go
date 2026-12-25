//go:build linux

package driverest

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// Release lets go of the drives below root when the unit turns off.
//
// The screen is dark as soon as Engine has ended, but systemd unmounts the drives only after every service has stopped, and this one
// saves the log of the evening first. So whoever took the card out in the dark took it out of a unit that still had it open, and
// Windows offered to repair it (discussion 554). A drive somebody still works with is asked for again until ctx ends; what is left
// then is systemd's, as before. Nothing is forced.
func Release(ctx context.Context, root string) { release(ctx, root, turningOff, unmount) }

func release(ctx context.Context, root string, off func(context.Context) bool, unmount func(string) error) {
	if !off(ctx) {
		return // only this service was stopped, by an update for example
	}
	for {
		b, err := os.ReadFile("/proc/self/mountinfo")
		if err != nil {
			return
		}
		busy := false
		for _, target := range onDrives(string(b), root) {
			busy = unmount(target) == unix.EBUSY || busy
		}
		if !busy {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func unmount(target string) error { return unix.Unmount(target, unix.UMOUNT_NOFOLLOW) }

// turningOff asks the unit's first process whether everything is being stopped.
func turningOff(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "systemctl", "is-system-running").Output() // not "running" is an error code, too
	return strings.TrimSpace(string(out)) == "stopping"
}

// onDrives lists the mounts root/<name> that are a real drive. Not the unit's own memory, which is shown there a second time, and not
// the views the mount hook puts over drives it may not write to: nothing is left to write on those.
func onDrives(mountinfo, root string) []string {
	type mount struct{ device, top, target string }
	var all []mount
	own := map[string]bool{}
	for line := range strings.SplitSeq(mountinfo, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		m := mount{f[2], f[3], unescape(f[4])}
		if m.target == "/data" || m.target == "/" {
			own[m.device] = true
		}
		all = append(all, m)
	}
	var out []string
	for i := len(all) - 1; i >= 0; i-- { // the last mounted first
		m := all[i]
		name, below := strings.CutPrefix(m.target, strings.TrimSuffix(root, "/")+"/")
		if below && name != "" && !strings.Contains(name, "/") && m.top == "/" && !own[m.device] && !strings.HasPrefix(m.device, "0:") {
			out = append(out, m.target)
		}
	}
	return out
}
