// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"runtime"
	"testing"
)

func TestRedoxSignalAddressRoundTrip(t *testing.T) {
	for _, address := range []uint64{0, 1, 0x12345678, 0xfedcba9876543210, ^uint64(0)} {
		got, preserved := runtime.RedoxSignalAddressRoundTrip(address)
		if got != address || !preserved {
			t.Errorf("set_sigaddr(%#x): got %#x, surrounding fields preserved=%v", address, got, preserved)
		}
	}
}
