// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

// Package refdata loads reference output recorded from the upstream
// WebRTC implementation, for tests that compare a port against it.
package refdata

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Entry is one line of a reference file: "key: sample sample ...".
type Entry struct {
	Key     string
	Samples []float32
}

// Parse reads every entry of a reference file, in file order. The tests
// embed the file with go:embed. It fails the test on a malformed or empty
// file.
func Parse(tb testing.TB, data string) []Entry {
	tb.Helper()
	var entries []Entry
	for line := range strings.Lines(data) {
		key, samples, found := strings.Cut(strings.TrimSuffix(line, "\n"), ":")
		require.True(tb, found, "missing key in line %q", line)

		entry := Entry{Key: key}
		for field := range strings.FieldsSeq(samples) {
			value, err := strconv.ParseFloat(field, 32)
			require.NoError(tb, err)
			entry.Samples = append(entry.Samples, float32(value))
		}
		entries = append(entries, entry)
	}
	require.NotEmpty(tb, entries, "no reference data")

	return entries
}

// SkipIfFusesMultiplyAdd skips a test that compares a port with upstream
// bit for bit on the architectures where the Go compiler fuses
// multiply-adds: the reference output is computed without them.
func SkipIfFusesMultiplyAdd(tb testing.TB) {
	tb.Helper()
	if FusesMultiplyAdd {
		tb.Skip("the reference output is computed without fused multiply-add")
	}
}
