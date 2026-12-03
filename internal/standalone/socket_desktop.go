//go:build !linux

package standalone

func socketGroup(_ string) (string, error) { return "0", nil }
