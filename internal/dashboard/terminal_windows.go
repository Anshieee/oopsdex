package dashboard

import (
	"fmt"
	"os"
	"syscall"
)

// Names and values from https://learn.microsoft.com/windows/console/setconsolemode
const (
	enableProcessedOutput           = 0x1
	enableVirtualTerminalProcessing = 0x4
)

var setConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

// prepareOutput tells the Windows console to understand terminal codes. Windows
// Terminal does that anyway; the older console window only does when asked.
func prepareOutput(screen *os.File) (restore func(), err error) {
	console := syscall.Handle(screen.Fd())
	var old uint32
	if err := syscall.GetConsoleMode(console, &old); err != nil {
		return nil, err
	}
	mode := old | enableProcessedOutput | enableVirtualTerminalProcessing
	if ok, _, err := setConsoleMode.Call(uintptr(console), uintptr(mode)); ok == 0 {
		return nil, fmt.Errorf("this window can't show the dashboard. Use Windows Terminal on Windows 10 or newer (%w)", err)
	}
	return func() { setConsoleMode.Call(uintptr(console), uintptr(old)) }, nil
}
