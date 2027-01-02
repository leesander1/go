// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

func defaultGOMAXPROCSInit()          {}
func defaultGOMAXPROCSUpdateGODEBUG() {}

func defaultGOMAXPROCS(_ int32) int32 {
	// CPU discovery is independent of the temporary single-P policy.
	// Keep both startup defaults and SetDefaultGOMAXPROCS within that policy.
	return 1
}
