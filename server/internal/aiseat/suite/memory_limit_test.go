package suite

import (
	"os"
	"runtime/debug"
	"testing"
)

// strengthMemoryLimit is this test binary's soft heap limit, 2.5 GiB.
// loadStrength keeps the whole strength suite, about 2 GB, live for the
// binary's life, and the default GC lets the heap reach twice the live
// size before it collects; under -race the detector's shadow memory
// multiplies that, to about 8 GB RSS. CI's `suite` shard runs this
// package beside cmd/boteval, which loads the same suite, on a 16 GB
// runner (#7426). A limit a little above the live size makes the GC
// collect sooner instead. It is soft: as the suite grows past it the GC
// collects more often, and nothing fails.
const strengthMemoryLimit = 5 << 29

func TestMain(m *testing.M) {
	debug.SetMemoryLimit(strengthMemoryLimit)
	os.Exit(m.Run())
}
