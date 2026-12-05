package cmd

import (
	"os"
	"os/exec"
)

func runProcess(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	return c.Run()
}

func startProcess(name string, args ...string) (*exec.Cmd, error) {
	c := exec.Command(name, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin

	if err := c.Start(); err != nil {
		return nil, err
	}

	return c, nil
}
