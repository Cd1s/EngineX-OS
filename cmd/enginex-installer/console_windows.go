//go:build windows

package main

import "syscall"

// Switch the Windows console input/output codepages to UTF-8 (65001) at startup
// so Chinese prompts and status messages render cleanly in cmd.exe / PowerShell
// instead of mojibake on legacy GBK/CP936 consoles.
func init() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	const cpUTF8 = 65001
	_, _, _ = kernel32.NewProc("SetConsoleOutputCP").Call(cpUTF8)
	_, _, _ = kernel32.NewProc("SetConsoleCP").Call(cpUTF8)
}
