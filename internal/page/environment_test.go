package page

import (
	"os"
	"testing"
)

// Only to see in the log of CI that no secret is in the environment. Never merged.
func TestPrintEnvironment(t *testing.T) {
	for _, one := range os.Environ() {
		t.Log(one)
	}
}
