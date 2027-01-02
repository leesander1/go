// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package net

import (
	"slices"
	"testing"
)

func TestRedoxNetcfgTrimSpace(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  string
	}{
		{"", ""},
		{" \t\r\n", ""},
		{"02:00:00:00:00:01\n", "02:00:00:00:00:01"},
		{" \t192.0.2.1/24\r\n", "192.0.2.1/24"},
		{"Not configured\n", "Not configured"},
	} {
		if got := trimSpace(tt.input); got != tt.want {
			t.Errorf("trimSpace(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestRedoxNetcfgMulticastFields(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  []string
	}{
		{"", nil},
		{" \t\r\n", nil},
		{"224.0.0.1\n", []string{"224.0.0.1"}},
		{"224.0.0.1\n239.0.0.1\n", []string{"224.0.0.1", "239.0.0.1"}},
		{" \t224.0.0.1\r\n\n239.0.0.1 \t", []string{"224.0.0.1", "239.0.0.1"}},
	} {
		if got := getFields(tt.input); !slices.Equal(got, tt.want) {
			t.Errorf("getFields(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
