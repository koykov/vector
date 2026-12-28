package vector

import (
	"runtime"
	"testing"
)

func TestHeapEscape(t *testing.T) {
	var vec Vector
	_ = vec.SetSrc([]byte("zzz"), false)
	r, _ := vec.AcquireNode(0)

	// grow stack
	growStack(1)

	if r.indirectVector() != &vec {
		t.FailNow()
	}
}

//go:noinline
func growStack(n int) byte {
	var buf [64 << 10]byte
	buf[n&(len(buf)-1)] = byte(n)
	b := buf[(n+1)&(len(buf)-1)]
	runtime.KeepAlive(&buf)
	return b
}
