package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func interactive() bool {
	for _, f := range []*os.File{os.Stdin, os.Stdout} {
		st, err := f.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	return true
}

func (c *console) showKey() {
	fmt.Fprintln(c.out, tr("saveToken"))
	fmt.Fprintln(c.out, c.token)
	fmt.Fprintln(c.out, tr("tokenOptions")+"\n  sudo sitepilot reset-token")
}

func writeKey(path, value string) error {
	return writePrivate(path, []byte(value+"\n"))
}

func writePrivate(path string, value []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".private-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err = temp.Write(value); err == nil {
		err = temp.Sync()
	}
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), path)
}

func rotateKey(path string, restart func() error) (string, error) {
	old, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	key := newID() + newID()
	if err = writeKey(path, key); err != nil {
		return "", err
	}
	if err = restart(); err != nil {
		if writeKey(path, strings.TrimSpace(string(old))) != nil || restart() != nil {
			return "", errors.New(tr("resetFail"))
		}
		return "", errors.New(tr("restored"))
	}
	return key, nil
}

func restartPanel() error {
	if err := exec.Command("systemctl", "restart", "sitepilot.service").Run(); err != nil {
		return err
	}
	if !panelReady(8 * time.Second) {
		return errors.New(tr("cliConnection"))
	}
	return nil
}

func (c *console) reset() error {
	if !interactive() {
		return errors.New(tr("interactiveOnly"))
	}
	if c.ask(tr("resetAsk")) != "RESET" {
		return errors.New(tr("cancelled"))
	}
	key, err := rotateKey("/etc/sitepilot/token", restartPanel)
	if err != nil {
		return err
	}
	c.token = key
	_ = os.Remove("/etc/sitepilot/.first")
	fmt.Fprintln(c.out, tr("resetOK"))
	c.showKey()
	return nil
}
