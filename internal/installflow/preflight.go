package installflow

import (
	"fmt"

	"github.com/Razael-Fox/Mux-NF/internal/platform"
)

// diskSafetyMargin is kept free on top of the archive size so extraction and
// temporary files do not immediately fill the device.
const diskSafetyMargin = 32 << 20

// minAvailableMemory aborts before processing when the OS reports less
// memory than this, instead of risking an OOM kill with no explanation.
const minAvailableMemory = 32 << 20

// Overridable probes, initialized to platform functions.
// Tests may override these to use mock implementations.
var FreeDiskBytes = platform.FreeDiskBytes
var AvailableMemoryBytes = platform.AvailableMemoryBytes

// DiskSpaceFailure returns a Failure when the download cache filesystem does not
// have room for the archive plus a safety margin. Returns nil when OK,
// archiveSize<=0, or probe error. The message is EXACTLY as
// status.go diskSpaceFailure, including HumanBytes formatting.
func DiskSpaceFailure(dir string, archiveSize int64) *Failure {
	if archiveSize <= 0 {
		return nil
	}
	free, err := FreeDiskBytes(dir)
	if err != nil {
		return nil
	}
	required := uint64(archiveSize) + uint64(diskSafetyMargin)
	if free >= required {
		return nil
	}
	return &Failure{
		Kind: KindDiskFull,
		Msg:  fmt.Sprintf("Disk full — free up space and retry (need %s, only %s free)", HumanBytes(required), HumanBytes(free)),
		Err:  nil,
	}
}

// MemoryPressureFailure returns a Failure when the OS reports too little
// available RAM to continue safely. Returns nil when OK or probe error.
// The message is EXACTLY as status.go memoryPressureFailure, including
// HumanBytes formatting.
func MemoryPressureFailure() *Failure {
	available, err := AvailableMemoryBytes()
	if err != nil {
		return nil
	}
	if available >= minAvailableMemory {
		return nil
	}
	return &Failure{
		Kind: KindMemory,
		Msg:  fmt.Sprintf("Low memory — close other apps and retry (only %s RAM available)", HumanBytes(available)),
		Err:  nil,
	}
}
