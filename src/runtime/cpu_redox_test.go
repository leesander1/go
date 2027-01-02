package runtime_test

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestRedoxCPUCount(t *testing.T) {
	data, err := os.ReadFile("/scheme/sys/cpu")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		value, ok := strings.CutPrefix(line, "CPUs:")
		if !ok {
			continue
		}
		want, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || want < 1 {
			t.Fatalf("invalid CPU count %q", value)
		}
		if got := runtime.RedoxCPUCount(); int(got) != want {
			t.Fatalf("getCPUCount() = %d, kernel reports %d", got, want)
		}
		if got := runtime.NumCPU(); got != want {
			t.Fatalf("NumCPU() = %d, kernel reports %d", got, want)
		}
		t.Logf("CPU discovery reports %d; production scheduling policy is unchanged", want)
		return
	}
	t.Fatal("kernel CPU information has no CPUs entry")
}
