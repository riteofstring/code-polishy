//go:build !windows

package pack

import (
	"os"

	"golang.org/x/sys/unix"
)

func waitForSkillStoreLock(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX)
}
