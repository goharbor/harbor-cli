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
package utils_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/repository"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type csvRow struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// captureStdout runs fn with os.Stdout redirected and returns what it wrote.
// A panic inside fn is turned into an error so the test reports it instead of
// crashing the whole package.
func captureStdout(t *testing.T, fn func() error) (out string, err error) {
	t.Helper()
	r, w, pipeErr := os.Pipe()
	require.NoError(t, pipeErr)
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()

	func() {
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("panic: %v", p)
			}
		}()
		err = fn()
	}()

	require.NoError(t, w.Close())
	var buf bytes.Buffer
	_, copyErr := io.Copy(&buf, r)
	require.NoError(t, copyErr)
	return buf.String(), err
}

func TestPrintFormatCSVDoesNotPanic(t *testing.T) {
	rows := []*csvRow{{Name: "alpha", Count: 1}, {Name: "beta", Count: 2}}

	t.Run("slice still prints rows", func(t *testing.T) {
		out, err := captureStdout(t, func() error { return utils.PrintFormat(rows, "csv") })
		require.NoError(t, err)
		assert.Equal(t, "Name,Count\nalpha,1\nbeta,2\n", out)
	})

	t.Run("api list response prints its payload", func(t *testing.T) {
		resp := repository.ListRepositoriesOK{Payload: []*models.Repository{{Name: "alpha"}, {Name: "beta"}}}
		for _, value := range []any{resp, &resp} {
			out, err := captureStdout(t, func() error { return utils.PrintFormat(value, "csv") })
			require.NoError(t, err)
			records, err := csv.NewReader(strings.NewReader(out)).ReadAll()
			require.NoError(t, err)
			require.Len(t, records, 3, "expected a header and two repository rows")
			nameColumn := slices.Index(records[0], "Name")
			require.NotEqual(t, -1, nameColumn, "missing Name column")
			assert.Equal(t, "alpha", records[1][nameColumn])
			assert.Equal(t, "beta", records[2][nameColumn])
			assert.NotContains(t, records[0], "Payload")
		}
	})

	t.Run("single object with a payload field prints one row", func(t *testing.T) {
		type event struct {
			Name    string
			Payload string
		}
		out, err := captureStdout(t, func() error {
			return utils.PrintFormat(event{Name: "alpha", Payload: "data"}, "csv")
		})
		require.NoError(t, err)
		assert.Equal(t, "Name,Payload\nalpha,data\n", out)
	})

	t.Run("single object prints one row", func(t *testing.T) {
		out, err := captureStdout(t, func() error { return utils.PrintFormat(csvRow{Name: "alpha", Count: 1}, "csv") })
		require.NoError(t, err)
		assert.Equal(t, "Name,Count\nalpha,1\n", out)
	})

	t.Run("harbor config prints its contexts", func(t *testing.T) {
		cfg := &utils.HarborConfig{
			CurrentCredentialName: "alice@example",
			Credentials: []utils.Credential{
				{Name: "alice@example", Username: "alice", Password: "secret", ServerAddress: "https://example"},
			},
		}
		out, err := captureStdout(t, func() error { return utils.PrintFormat(cfg, "csv") })
		require.NoError(t, err)
		assert.Equal(t, "Name,Username,Password,ServerAddress\nalice@example,alice,secret,https://example\n", out)
	})

	t.Run("unsupported value returns an error", func(t *testing.T) {
		_, err := captureStdout(t, func() error {
			return utils.PrintFormat(map[string]int{"a": 1}, "csv")
		})
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "panic")
	})
}
