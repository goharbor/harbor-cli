// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package utils

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadSecretLine(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"newline", "Harbor12345\n", "Harbor12345"},
		{"no trailing newline", "Harbor12345", "Harbor12345"},
		{"crlf", "Harbor12345\r\n", "Harbor12345"},
		{"keeps inner and edge spaces", " pass word \n", " pass word "},
		{"only first line", "first\nsecond\n", "first"},
		{"empty", "", ""},
		{"trailing cr without newline is kept", "Harbor12345\r", "Harbor12345\r"},
		{"only one crlf removed", "Harbor12345\r\r\n", "Harbor12345\r"},
		{"only one newline removed", "Harbor12345\n\n", "Harbor12345"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readSecretLine(strings.NewReader(tt.in))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestReadSecret_Pipe covers the non-terminal path end to end: stdin is a pipe,
// as with `echo pw | harbor login --password-stdin`.
func TestReadSecret_Pipe(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	_, err = w.WriteString("Harbor12345\n")
	require.NoError(t, err)
	require.NoError(t, w.Close())

	orig := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = orig; r.Close() })

	// Capture stdout: scripts must not get a prompt mixed into their output.
	outR, outW, err := os.Pipe()
	require.NoError(t, err)
	origOut := os.Stdout
	os.Stdout = outW
	t.Cleanup(func() { os.Stdout = origOut })

	got, err := ReadSecret("Password: ")
	require.NoError(t, outW.Close())
	os.Stdout = origOut
	out, readErr := io.ReadAll(outR)
	require.NoError(t, readErr)

	require.NoError(t, err)
	assert.Equal(t, "Harbor12345", got)
	assert.Empty(t, string(out), "no prompt expected on piped input")
}
