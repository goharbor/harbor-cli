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
package user

import (
	"os"
	"testing"

	"github.com/spf13/cobra"
)

func TestUserPasswordChangeCmd_Metadata(t *testing.T) {
	cmd := UserPasswordChangeCmd()

	if cmd == nil {
		t.Fatal("command should not be nil")
	}

	if cmd.Use != "password" {
		t.Fatalf("expected command 'password', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Fatal("Short description should not be empty")
	}
}

func TestUserPasswordChangeCmd_RunExists(t *testing.T) {
	cmd := UserPasswordChangeCmd()

	if cmd.RunE == nil {
		t.Fatal("Run function should be defined")
	}
}

func TestUserPasswordChangeCmd_IsCobraCommand(t *testing.T) {
	cmd := UserPasswordChangeCmd()

	if _, ok := interface{}(cmd).(*cobra.Command); !ok {
		t.Fatal("expected cobra command")
	}
}

func TestReadNewPasswordStdin_Pipe(t *testing.T) {
	cases := map[string]struct {
		input   string
		want    string
		wantErr bool
	}{
		"single line":     {input: "Harbor12345\n", want: "Harbor12345"},
		"no confirmation": {input: "Harbor12345\nOther123\n", want: "Harbor12345"},
		"empty":           {input: "", wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.WriteString(tc.input); err != nil {
				t.Fatal(err)
			}
			w.Close()
			orig := os.Stdin
			os.Stdin = r
			defer func() { os.Stdin = orig; r.Close() }()

			got, err := readNewPasswordStdin()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
