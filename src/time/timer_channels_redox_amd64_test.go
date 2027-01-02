// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox && amd64

package time_test

import (
	"testing"
	"time"
)

func TestRedoxTimerChannelDefaults(t *testing.T) {
	if time.AsyncTimerChanForOS() {
		t.Fatal("Redox/amd64 must not force asynchronous timer channels")
	}
	for _, test := range []struct {
		name, godebug string
		capacity      int
	}{
		{"default", "", 0},
		{"sync", "asynctimerchan=0", 0},
		{"legacy", "asynctimerchan=1", 1},
		{"async", "asynctimerchan=2", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("GODEBUG", test.godebug)
			timer := time.NewTimer(time.Hour)
			defer timer.Stop()
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			if got := cap(timer.C); got != test.capacity {
				t.Errorf("timer channel capacity = %d, want %d", got, test.capacity)
			}
			if got := cap(ticker.C); got != test.capacity {
				t.Errorf("ticker channel capacity = %d, want %d", got, test.capacity)
			}
		})
	}
}
