//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

const (
	fsctlSetReparsePoint   = 0x000900A4 // FSCTL_SET_REPARSE_POINT
	ioReparseTagMountPoint = 0xA0000003 // IO_REPARSE_TAG_MOUNT_POINT
)

// reparseMountPointHeader is the fixed-size portion of a mount-point
// REPARSE_DATA_BUFFER, serialized little-endian. The variable-length
// PathBuffer (substitute name + print name) is appended separately.
type reparseMountPointHeader struct {
	ReparseTag           uint32
	ReparseDataLength    uint16
	Reserved             uint16
	SubstituteNameOffset uint16
	SubstituteNameLength uint16
	PrintNameOffset      uint16
	PrintNameLength      uint16
}

// encodeMountPoint builds the REPARSE_DATA_BUFFER byte payload that turns a
// directory into a junction pointing at target.
func encodeMountPoint(target string) []byte {
	abs, _ := filepath.Abs(target)

	// The NT-form substitute name is prefixed with "\??\".
	substitute := `\??\` + abs
	printName := abs

	sub16 := utf16.Encode([]rune(substitute + "\x00"))
	print16 := utf16.Encode([]rune(printName + "\x00"))

	// ReparseDataLength = the 8 bytes of offset/length fields + both strings.
	dataLen := 8 + len(sub16)*2 + len(print16)*2

	hdr := reparseMountPointHeader{
		ReparseTag:           ioReparseTagMountPoint,
		ReparseDataLength:    uint16(dataLen),
		SubstituteNameOffset: 0,
		SubstituteNameLength: uint16((len(sub16) - 1) * 2), // exclude NUL
		PrintNameOffset:      uint16(len(sub16) * 2),
		PrintNameLength:      uint16((len(print16) - 1) * 2),
	}

	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, &hdr)
	_ = binary.Write(&buf, binary.LittleEndian, sub16)
	_ = binary.Write(&buf, binary.LittleEndian, print16)
	return buf.Bytes()
}

// CreateJunction creates a directory junction at link that points at target.
// The link directory must not already exist; it is cleaned up on any error.
func CreateJunction(target, link string) error {
	linkAbs, err := filepath.Abs(link)
	if err != nil {
		return err
	}

	if err := os.Mkdir(linkAbs, 0777); err != nil {
		return fmt.Errorf("创建链接目录失败: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(linkAbs) }

	name, err := windows.UTF16PtrFromString(linkAbs)
	if err != nil {
		cleanup()
		return err
	}

	// Open the freshly created directory with backup semantics so we can
	// attach a reparse point to it.
	handle, err := windows.CreateFile(
		name,
		windows.GENERIC_WRITE,
		0,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		cleanup()
		return fmt.Errorf("打开链接目录失败: %w", err)
	}
	defer windows.CloseHandle(handle)

	data := encodeMountPoint(target)
	var returned uint32
	if err := windows.DeviceIoControl(
		handle,
		fsctlSetReparsePoint,
		&data[0],
		uint32(len(data)),
		nil,
		0,
		&returned,
		nil,
	); err != nil {
		cleanup()
		return fmt.Errorf("设置重分析点失败: %w", err)
	}
	return nil
}
