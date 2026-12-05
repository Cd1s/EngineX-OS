package dvs

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"strconv"
)

var hwPCM = regexp.MustCompile(`^(plug)?hw:[0-9]{1,3},[0-9]{1,3}(,[0-9]{1,3})?$`)

// ALSACapture runs alsa-utils arecord off the audio thread. It never probes
// devices or tries a default mixer/codec route. Cancel ctx to abort a stall.
func ALSACapture(ctx context.Context, device string, rate int, s Sink, diagnostics io.Writer) error {
	return captureCommand(ctx, device, rate, s, diagnostics, exec.CommandContext)
}
func captureCommand(ctx context.Context, device string, rate int, s Sink, diagnostics io.Writer,
	command func(context.Context, string, ...string) *exec.Cmd) error {
	if !hwPCM.MatchString(device) || !validRate(rate) {
		return errors.New("specify numeric hw:C,D or plughw:C,D and 44100/48000 Hz")
	}
	cmd := command(ctx, "arecord", "-D", device, "-t", "raw", "-c", "2", "-f", "S16_LE", "-r", strconv.Itoa(rate), "-")
	cmd.Stderr = diagnostics
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		_ = pipe.Close()
		return err
	}
	err = ReadPCM(pipe, s)
	_ = pipe.Close()
	if err != nil {
		_ = cmd.Process.Kill()
	}
	status := cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	return status
}
