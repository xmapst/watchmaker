package watchmaker

import "golang.org/x/sys/unix"

func restoredRegistersEqual(before, after unix.PtraceRegs) bool {
	// While single-step is enabled, Linux sets PSTATE.SS on PTRACE_SETREGSET.
	// PTRACE_DETACH disables single-step before the tracee resumes.
	const pstateSingleStep = 1 << 21
	before.Pstate &^= pstateSingleStep
	after.Pstate &^= pstateSingleStep
	return before == after
}
