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
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func pluralise(value int, unit string) string {
	if value == 1 {
		return fmt.Sprintf("%d %s ago", value, unit)
	}
	return fmt.Sprintf("%d %ss ago", value, unit)
}

func FormatCreatedTime(timestamp string) (string, error) {
	t, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return "", err
	}

	duration := time.Since(t)

	minutes := int(duration.Minutes())
	hours := int(duration.Hours())
	days := int(duration.Hours() / 24)

	if minutes < 60 {
		return pluralise(minutes, "minute"), nil
	} else if hours < 24 {
		return pluralise(hours, "hour"), nil
	} else {
		return pluralise(days, "day"), nil
	}
}

func FormatUrl(url string) string {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	url = strings.TrimRight(url, "/")
	url = strings.TrimLeft(url, "/")

	return url
}

func FormatSize(size int64) string {
	if size < 0 {
		return "Unlimited"
	}
	const (
		_         = iota
		KiB int64 = 1 << (10 * iota)
		MiB
		GiB
		TiB
	)

	switch {
	case size >= TiB:
		return fmt.Sprintf("%.2fTiB", float64(size)/float64(TiB))
	case size >= GiB:
		return fmt.Sprintf("%.2fGiB", float64(size)/float64(GiB))
	case size >= MiB:
		return fmt.Sprintf("%.2fMiB", float64(size)/float64(MiB))
	case size >= KiB:
		return fmt.Sprintf("%.2fKiB", float64(size)/float64(KiB))
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func FormatCount(count int64) string {
	if count < 0 {
		return "Unlimited"
	}
	return strconv.FormatInt(count, 10)
}

// ValidateUserName checks if the username is valid by length and allowed characters.
func ValidateUserName(username string) bool {
	username = strings.TrimSpace(username)
	return len(username) >= 1 && len(username) <= 255 && !strings.ContainsAny(username, `,"~#%$`)
}

// MaxUserCommentLength is the longest user comment Harbor accepts, in bytes.
const MaxUserCommentLength = 30

// ValidateComment checks that a user comment fits Harbor's length limit.
func ValidateComment(comment string) error {
	if len(comment) > MaxUserCommentLength {
		return fmt.Errorf("comment must be at most %d characters", MaxUserCommentLength)
	}
	return nil
}

func ValidateEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(email)
}

func ValidateConfigPath(configPath string) bool {
	pattern := `^[\w./-]{1,255}\.(yaml|yml)$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(configPath)
}

func ValidateFL(name string) bool {
	pattern := `^[A-Za-z]{1,20}\s[A-Za-z]{1,20}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(name)
}

// check if the password format is valid
func ValidatePassword(password string) error {
	password = strings.TrimSpace(password)
	if password == "" {
		return errors.New("password cannot be empty or only spaces")
	}

	if len(password) < 8 || len(password) > 256 {
		return errors.New("wrong! the password length must be at least 8 characters and at most 256 characters")
	}
	// checking the password has a minimum of one lower case letter
	if done, _ := regexp.MatchString("([a-z])+", password); !done {
		return errors.New("wrong! the password doesn't have a lowercase letter")
	}

	// checking the password has a minimum of one upper case letter
	if done, _ := regexp.MatchString("([A-Z])+", password); !done {
		return errors.New("wrong! the password doesn't have an uppercase letter")
	}

	// checking if the password has a minimum of one digit
	if done, _ := regexp.Match("([0-9])+", []byte(password)); !done {
		return errors.New("wrong! the password doesn't have a digit number")
	}

	return nil
}

// check if the tag name is valid
func ValidateTagName(tagName string) bool {
	pattern := `^[\w][\w.-]{0,127}$`

	re := regexp.MustCompile(pattern)

	return re.MatchString(tagName)
}

// check if the project name is valid
func ValidateProjectName(projectName string) bool {
	pattern := `^[a-z0-9][a-z0-9._-]{0,254}$`

	re := regexp.MustCompile(pattern)

	return re.MatchString(projectName)
}

// ParseStorageLimit converts a project storage limit to bytes. It accepts -1
// for no limit, a plain number of bytes, or a whole number with a MiB, GiB or
// TiB unit (for example 10GiB). The limit cannot exceed 1024 TiB.
func ParseStorageLimit(sl string) (int64, error) {
	if n, err := strconv.ParseInt(sl, 10, 64); err == nil {
		if n < -1 || n > maxStorageBytes {
			return 0, errors.New("the storage limit must be -1 for no limit or between 0 and 1024 TiB")
		}
		return n, nil
	}

	n, err := StorageStringToBytes(sl)
	if err != nil {
		return 0, fmt.Errorf("invalid storage limit %q: use -1, a number of bytes, or a value with MiB, GiB or TiB (e.g. 10GiB): %w", sl, err)
	}
	return n, nil
}

func ValidateStorageLimit(sl string) error {
	_, err := ParseStorageLimit(sl)
	return err
}

func ValidateRegistryName(rn string) bool {
	pattern := `^[\w][\w.-]{0,63}$`

	re := regexp.MustCompile(pattern)

	return re.MatchString(rn)
}

// MaxPageSize is the maximum supported value for the page size parameter.
const MaxPageSize int64 = 100

// ValidatePagination validates page and page size parameters.
func ValidatePagination(page, pageSize int64) error {
	if page < 1 {
		return fmt.Errorf("page number must be greater than or equal to 1")
	}

	if pageSize < 0 {
		return fmt.Errorf("page size must be greater than or equal to 0")
	}

	if pageSize > MaxPageSize {
		return fmt.Errorf("page size should be less than or equal to %d", MaxPageSize)
	}

	return nil
}

// ValidateURL checks if the URL has valid format, non-empty host, and host is a valid IP or domain.
// Domain regex: labels must start/end with alphanumeric, can contain hyphens, max 63 chars, TLD min 2 letters.
func ValidateURL(rawURL string) error {
	var domainNameRegex = regexp.MustCompile(`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)

	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %v", err)
	}

	host := parsedURL.Hostname()
	if host == "" {
		return fmt.Errorf("URL must contain a valid host")
	}

	if net.ParseIP(host) != nil {
		return nil
	}

	if host == "localhost" {
		return nil
	}

	if !domainNameRegex.MatchString(host) {
		return fmt.Errorf("invalid host: must be a valid IP address or domain name")
	}

	return nil
}

func PrintFormat[T any](resp T, format string) error {
	if format == "json" {
		PrintPayloadInJSONFormat(resp)
		return nil
	}
	if format == "yaml" {
		PrintPayloadInYAMLFormat(resp)
		return nil
	}
	if format == "csv" {
		PrintPayloadInCSVFormat(resp)
		return nil
	}
	return fmt.Errorf("unable to output in the specified '%s' format", format)
}

func EmptyStringValidator(variable string) func(string) error {
	return func(str string) error {
		if str == "" {
			return fmt.Errorf("%s cannot be empty", variable)
		}
		return nil
	}
}

// CamelCaseToHR converts camelCase to Human Readable form.
func CamelCaseToHR(s string) string {
	var result []string
	var word []rune
	runes := []rune(s)

	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 {
			prev := runes[i-1]
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if prev != ' ' && (!unicode.IsUpper(prev) || nextIsLower) {
				result = append(result, string(word))
				word = []rune{r}
				continue
			}
		}
		word = append(word, r)
	}
	result = append(result, string(word))

	// Capitalize the first letter of each word
	for i, wordStr := range result {
		if len(wordStr) > 0 {
			wRunes := []rune(wordStr)
			wRunes[0] = unicode.ToUpper(wRunes[0])
			result[i] = string(wRunes)
		}
	}

	return strings.Join(result, " ")
}
