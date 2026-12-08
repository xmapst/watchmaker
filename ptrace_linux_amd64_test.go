package watchmaker

import "golang.org/x/sys/unix"

func restoredRegistersEqual(before, after unix.PtraceRegs) bool {
	return before == after
}
