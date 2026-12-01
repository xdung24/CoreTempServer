//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	fileMapRead = 0x0004
)

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	openFileMappingW  = kernel32.NewProc("OpenFileMappingW")
	mapViewOfFile     = kernel32.NewProc("MapViewOfFile")
	unmapViewOfFile   = kernel32.NewProc("UnmapViewOfFile")
	closeHandle       = kernel32.NewProc("CloseHandle")
	readProcessMemory = kernel32.NewProc("ReadProcessMemory")
)

func readSharedData() (sharedDataEx, error) {
	name, err := syscall.UTF16PtrFromString("CoreTempMappingObjectEx")
	if err != nil {
		return sharedDataEx{}, fmt.Errorf("prepare shared memory name: %w", err)
	}

	handle, _, callErr := openFileMappingW.Call(
		fileMapRead,
		0,
		uintptr(unsafe.Pointer(name)),
	)
	runtime.KeepAlive(name)
	if handle == 0 {
		return sharedDataEx{}, windowsCallError("open Core Temp shared memory", callErr)
	}
	defer closeHandle.Call(handle)

	size := unsafe.Sizeof(sharedDataEx{})
	view, _, callErr := mapViewOfFile.Call(
		handle,
		fileMapRead,
		0,
		0,
		uintptr(size),
	)
	if view == 0 {
		return sharedDataEx{}, windowsCallError("map Core Temp shared memory", callErr)
	}
	defer unmapViewOfFile.Call(view)

	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return sharedDataEx{}, fmt.Errorf("get current process handle: %w", err)
	}
	buffer := make([]byte, int(size))
	var bytesRead uintptr
	ok, _, callErr := readProcessMemory.Call(
		uintptr(process),
		view,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(size),
		uintptr(unsafe.Pointer(&bytesRead)),
	)
	runtime.KeepAlive(buffer)
	if ok == 0 {
		return sharedDataEx{}, windowsCallError("copy Core Temp shared memory", callErr)
	}
	if bytesRead != size {
		return sharedDataEx{}, fmt.Errorf("read %d bytes from Core Temp shared memory; expected %d", bytesRead, size)
	}

	var data sharedDataEx
	if err := binary.Read(bytes.NewReader(buffer), binary.LittleEndian, &data); err != nil {
		return sharedDataEx{}, fmt.Errorf("decode Core Temp shared memory: %w", err)
	}
	return data, nil
}

func windowsCallError(operation string, callErr error) error {
	if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
		return fmt.Errorf("%s: %w", operation, errno)
	}
	return fmt.Errorf("%s failed", operation)
}
