package standalone

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
)

func socketGroup(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("inspect local Docker socket %s: %w", path, err)
	}
	if info.Mode()&os.ModeSocket == 0 {
		return "", fmt.Errorf("Docker socket %s is not a Unix socket", path)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", fmt.Errorf("could not read group for Docker socket %s", path)
	}
	return strconv.FormatUint(uint64(stat.Gid), 10), nil
}
