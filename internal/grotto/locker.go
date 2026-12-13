package grotto

import (
	"os"
	"path"
	"syscall"
)

const lockfile = "grottolock"

func (lake *Lake) CreateLockfile() error {
	file := path.Join(lake.grotto.lockDir, lockfile)
	fp, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		lake.grotto.log(_error, "unable to create lock file: %v", err)
		return err
	}
	lake.lockFile = fp
	return nil
}

func (lake *Lake) CleanupLockfile() error {
	file := path.Join(lake.grotto.lockDir, lockfile)
	err := os.Remove(file)
	if err != nil {
		lake.grotto.log(_error, "unable to cleanup lock file: %v", err)
		return err
	}
	lake.lockFile = nil
	return nil
}

func (lake *Lake) Lock() error {
	// Acquire an exclusive lock (blocks until available)
	// Use syscall.LOCK_EX|syscall.LOCK_NB for non-blocking
	err := syscall.Flock(int(lake.lockFile.Fd()), syscall.LOCK_EX)
	if err != nil {
		lake.grotto.log(_error, "unable to lock file: %v", err)
		return err
	}
	lake.isLocked = true
	return nil
}

func (lake *Lake) Unlock() error {
	err := syscall.Flock(int(lake.lockFile.Fd()), syscall.LOCK_UN)
	if err != nil {
		lake.grotto.log(_error, "unable to unlock file: %v", err)
		return err
	}
	lake.isLocked = false
	return nil
}
