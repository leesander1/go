// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

func RedoxSignalAddressRoundTrip(address uint64) (uint64, bool) {
	info := siginfo{
		si_signo: 17, si_errno: 5, si_code: 7, si_pid: 123, si_uid: 456,
		si_addr: 0x12345678, si_status: 9, si_value: 0x87654321,
	}
	want := info
	want.si_addr = uintptr(address)
	context := sigctxt{info: &info}
	context.set_sigaddr(address)
	return context.sigaddr(), info == want
}
