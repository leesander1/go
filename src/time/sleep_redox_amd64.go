// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox && amd64

package time

func asyncTimerChanForOS() bool {
	return false
}
