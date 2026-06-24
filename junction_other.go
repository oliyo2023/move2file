//go:build !windows

package main

import "errors"

// CreateJunction is unsupported off Windows.
func CreateJunction(target, link string) error {
	return errors.New("目录联接 (junction) 仅在 Windows 上支持")
}
