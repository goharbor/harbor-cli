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
package logger

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrettyHandler_WithAttrs_PreservesConfigAndAttrs(t *testing.T) {
	var buf bytes.Buffer
	baseHandler := NewPrettyHandler(&buf, slog.LevelDebug)
	baseLogger := slog.New(baseHandler)

	derived := baseLogger.With("env", "prod")
	require.NotPanics(t, func() {
		derived.Info("server started", "port", 8080)
	})

	out := buf.String()
	assert.Contains(t, out, "server started")
	assert.Contains(t, out, "env")
	assert.Contains(t, out, "prod")
	assert.Contains(t, out, "port")
	assert.Contains(t, out, "8080")

	// Parent handler must not retain derived attributes.
	buf.Reset()
	baseLogger.Info("base message")
	assert.NotContains(t, buf.String(), "env")

	// Empty attrs returns the same handler instance.
	assert.Same(t, baseHandler, baseHandler.WithAttrs(nil))
}

func TestPrettyHandler_WithGroup_PreservesConfigAndPrefixesKeys(t *testing.T) {
	var buf bytes.Buffer
	baseHandler := NewPrettyHandler(&buf, slog.LevelDebug)
	baseLogger := slog.New(baseHandler)

	grouped := baseLogger.WithGroup("http").WithGroup("req")
	require.NotPanics(t, func() {
		grouped.Info("request handled", "method", "GET")
	})

	out := buf.String()
	assert.Contains(t, out, "request handled")
	assert.Contains(t, out, "http.req.method")
	assert.Contains(t, out, "GET")

	// Empty group name returns the same handler instance.
	assert.Same(t, baseHandler, baseHandler.WithGroup(""))
}

func TestPrettyHandler_Enabled_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	h := NewPrettyHandler(&buf, slog.LevelWarn)
	ctx := context.Background()

	assert.False(t, h.Enabled(ctx, slog.LevelInfo))
	assert.True(t, h.Enabled(ctx, slog.LevelWarn))
	assert.True(t, h.Enabled(ctx, slog.LevelError))

	// Derived handlers preserve the level.
	withAttrs := h.WithAttrs([]slog.Attr{slog.String("k", "v")})
	withGroup := h.WithGroup("grp")
	assert.False(t, withAttrs.Enabled(ctx, slog.LevelInfo))
	assert.True(t, withAttrs.Enabled(ctx, slog.LevelWarn))
	assert.False(t, withGroup.Enabled(ctx, slog.LevelInfo))
	assert.True(t, withGroup.Enabled(ctx, slog.LevelError))

	// Nil level defaults to slog.LevelInfo.
	nilLevel := NewPrettyHandler(&buf, nil)
	assert.False(t, nilLevel.Enabled(ctx, slog.LevelDebug))
	assert.True(t, nilLevel.Enabled(ctx, slog.LevelInfo))
}

func TestPrettyHandler_ConcurrentLogging_SharedMutex(t *testing.T) {
	var buf bytes.Buffer
	base := slog.New(NewPrettyHandler(&buf, slog.LevelDebug))
	withAttr := base.With("worker", "a")
	withGroup := base.WithGroup("job")

	const goroutines = 12
	const logsPerGoroutine = 20

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := range goroutines {
		go func(id int) {
			defer wg.Done()
			for i := range logsPerGoroutine {
				msg := fmt.Sprintf("msg-%d-%d", id, i)
				switch id % 3 {
				case 0:
					base.Info(msg, "idx", i)
				case 1:
					withAttr.Info(msg, "idx", i)
				default:
					withGroup.Info(msg, "idx", i)
				}
			}
		}(g)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	// Each log call emits 1 header line + 1 ("base"/"job") or 2 ("withAttr") attr lines.
	assert.GreaterOrEqual(t, len(lines), goroutines*logsPerGoroutine*2)
	for g := range goroutines {
		for i := range logsPerGoroutine {
			assert.Contains(t, buf.String(), fmt.Sprintf("msg-%d-%d", g, i))
		}
	}
}
