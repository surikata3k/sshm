// Package sshexec locates the OpenSSH client and builds commands to run it.
package sshexec

import (
	"errors"
	"os"
	"os/exec"
)

// ErrNoSSH is returned when the ssh client cannot be found.
var ErrNoSSH = errors.New("ssh not found in PATH: install the OpenSSH client (Settings > Apps > Optional features > OpenSSH Client)")

// Binary returns the path of the ssh executable.
func Binary() (string, error) {
	p, err := exec.LookPath("ssh")
	if err != nil {
		return "", ErrNoSSH
	}
	return p, nil
}

// Connect returns a command that opens an interactive session to alias,
// using the given config file. Extra args are passed to ssh after the alias
// (e.g. a remote command).
func Connect(configPath, alias string, extra ...string) (*exec.Cmd, error) {
	bin, err := Binary()
	if err != nil {
		return nil, err
	}
	args := []string{}
	if configPath != "" {
		args = append(args, "-F", configPath)
	}
	args = append(args, alias)
	args = append(args, extra...)
	return exec.Command(bin, args...), nil
}

// Attach wires cmd to the current terminal.
func Attach(cmd *exec.Cmd) *exec.Cmd {
	if cmd.Stdin == nil {
		cmd.Stdin = os.Stdin
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}
