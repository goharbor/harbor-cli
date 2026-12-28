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
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// StdinIsTerminal reports whether stdin is an interactive terminal.
func StdinIsTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) // #nosec G115 - fd fits in int on all supported platforms
}

// ReadSecret reads a secret from stdin. On a terminal it prints prompt and reads
// without echo; otherwise (piped or redirected input) it reads the first line
// without prompting. Only the line ending is removed, so other whitespace is kept.
func ReadSecret(prompt string) (string, error) {
	if StdinIsTerminal() {
		fd := int(os.Stdin.Fd()) // #nosec G115 - fd fits in int on all supported platforms
		fmt.Print(prompt)
		b, err := term.ReadPassword(fd)
		fmt.Println() // move to the next line after input
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return readSecretLine(os.Stdin)
}

// readSecretLine returns the first line of r without its line ending.
func readSecretLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	// Strip one line ending (LF or CRLF) only; any other trailing bytes are part of the secret.
	if strings.HasSuffix(line, "\n") {
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	}
	return line, nil
}
