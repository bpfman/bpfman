package builtins

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVethMAC(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "02:00:c6:33:64:06", vethMAC("198.51.100.6"))
	assert.Equal(t, "02:00:c6:33:64:05", vethMAC("198.51.100.5"))
}
