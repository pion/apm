// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package refdata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	assert.Equal(t, []Entry{
		{Key: "a 0", Samples: []float32{1, -2.5}},
		{Key: "b 1", Samples: []float32{300}},
	}, Parse(t, "a 0: 1 -2.5\nb 1: 3e2\n"))
}
