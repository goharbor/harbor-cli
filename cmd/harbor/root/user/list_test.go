// Copyright The Harbor Authors
// SPDX-License-Identifier: Apache-2.0

package user

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestUserListEmptyOutputFormat(t *testing.T) {
	useFakeUserServer(t, map[string]int64{})

	for _, format := range []string{"json", "yaml", ""} {
		t.Run("format="+format, func(t *testing.T) {
			viper.Set("output-format", format)
			t.Cleanup(func() { viper.Set("output-format", "") })

			output := captureStdout(t, func() {
				cmd := UserListCmd()
				if err := cmd.RunE(cmd, nil); err != nil {
					t.Fatalf("list users: %v", err)
				}
			})

			want := "[]"
			if format == "" {
				want = "No users found"
			}
			if got := strings.TrimSpace(output); got != want {
				t.Fatalf("output = %q, want %q", got, want)
			}
		})
	}
}

func captureStdout(t *testing.T, run func()) string {
	t.Helper()

	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create pipe: %v", err)
	}
	os.Stdout = writer
	run()
	if err := writer.Close(); err != nil {
		t.Fatalf("close pipe writer: %v", err)
	}
	os.Stdout = original

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		t.Fatalf("read captured output: %v", err)
	}
	return buf.String()
}
