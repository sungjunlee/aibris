//go:build darwin

package apfs

import (
	"bytes"
	"fmt"
	"os/exec"
)

var LookPath = exec.LookPath
var RunTMUtil = func(args ...string) ([]byte, error) {
	cmd := exec.Command("tmutil", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		out := stdout.Bytes()
		if stderr.Len() > 0 {
			if len(out) > 0 && !bytes.HasSuffix(out, []byte("\n")) {
				out = append(out, '\n')
			}
			out = append(out, stderr.Bytes()...)
		}
		return out, FormatError(args, err, out)
	}
	return stdout.Bytes(), nil
}

func List() (int, error) {
	if _, err := LookPath("tmutil"); err != nil {
		return 0, fmt.Errorf("tmutil is not available")
	}
	out, err := RunTMUtil("listlocalsnapshots", "/")
	if err != nil {
		return 0, err
	}
	return ParseCount(out), nil
}

func Thin() error {
	if _, err := LookPath("tmutil"); err != nil {
		return fmt.Errorf("tmutil is not available")
	}
	_, err := RunTMUtil("thinlocalsnapshots", "/", fmt.Sprintf("%d", PurgeBytes), Urgency)
	return err
}
