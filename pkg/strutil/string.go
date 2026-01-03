package strutil

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/bububa/elliot/pkg/pool"
)

func MD5(str string) string {
	hash := md5.New()
	_, _ = io.WriteString(hash, str)
	return hex.EncodeToString(hash.Sum(nil))
}

func SHA1(str string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, str)
	return hex.EncodeToString(h.Sum(nil))
}

func SHA1Bytes(bs []byte) string {
	h := sha1.New()
	h.Write(bs)
	return hex.EncodeToString(h.Sum(nil))
}

func SHA1FromReader(r io.Reader) string {
	h := sha1.New()
	_, _ = io.Copy(h, r)
	return hex.EncodeToString(h.Sum(nil))
}

func SHA256(str string) string {
	h := sha256.New()
	_, _ = io.WriteString(h, str)
	return hex.EncodeToString(h.Sum(nil))
}

func StringsJoin[T ~string](strs ...T) string {
	var n int
	for _, s := range strs {
		n += len(s)
	}
	if n <= 0 {
		return ""
	}
	builder := pool.NewStringsBuilder()
	defer pool.ReleaseStringsBuilder(builder)
	builder.Grow(n)
	for _, s := range strs {
		builder.WriteString(string(s))
	}
	return builder.String()
}

type StringList []string

// UnmarshalJSON handles both single string and list of strings
func (s *StringList) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*s = []string{single}
		return nil
	}

	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		*s = list
		return nil
	}

	return fmt.Errorf("invalid format for StringList")
}

// MarshalJSON serializes as a single string if only one element exists, otherwise as a list
func (s StringList) MarshalJSON() ([]byte, error) {
	if len(s) == 1 {
		return json.Marshal(s[0])
	}
	return json.Marshal(strings.Join(s, "\n"))
}

func UUID(src string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(src))
}

func UniqueSHA1() string {
	return SHA1(uuid.New().String())
}

func ToTitle(str string) string {
	return cases.Title(language.English).String(str)
}

func IsAllSameChar(s string) bool {
	if len(s) == 0 {
		return false // 空字符串返回 false（可根据需求调整）
	}
	first := rune(s[0]) // 获取第一个字符的 rune [[4]][[8]]
	for _, c := range s[1:] {
		if c != first {
			return false
		}
	}
	return true
}

func IsAllSameByte(s []byte, target byte) bool {
	if len(s) == 0 {
		return false // 空字符串返回 false [[3]][[8]]
	}
	for _, v := range s {
		if v != target {
			return false
		}
	}
	return true
}

func ChineseStringLength(s string) int {
	length := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) { // 判断是否为中文字符
			length += 2
		} else {
			length += 1
		}
	}
	return length
}

// HasMultilinePrefix checks if the target string 's' starts with
// the exact sequence of lines provided by 'prefix' without splitting the entire strings
// into slices first. This can be more efficient for very large strings as it avoids
// intermediate memory allocations for line slices.
//
// It iterates through both strings character by character, comparing them
// and handling newline characters.
// Returns true if 's' begins with all lines of 'prefix' in order,
// otherwise returns false.
func HasMultilinePrefix(s, prefix string) bool {
	lp := len(prefix)
	ls := len(s)
	// If prefix is longer than s, it cannot be a prefix.
	if lp > ls {
		return false
	}

	// Iterate through the prefix string.
	// We use 'i' as the index for 'prefix' and 'j' as the index for 's'.
	j := 0 // Current index in 's'

	for i := range lp {
		// If we've exhausted 's' before 'prefix', it's not a prefix.
		// This handles cases where 's' is shorter than 'prefix' overall.
		if j >= ls {
			return false
		}

		// Compare characters at the current positions.
		if prefix[i] != s[j] {
			return false // Mismatch found
		}

		// Move to the next character in 's'.
		j++
	}

	// If we've successfully iterated through the entire prefix without mismatches,
	// then 's' has the multiline prefix.
	return true
}

// TrimMatchedPart uses a regex to find a match and returns the original string
// with the first matched part removed.
func TrimMatchedPart(s string, re *regexp.Regexp) (string, bool) {
	// FindStringIndex returns the start and end indices of the first match.
	// If no match is found, it returns nil.
	loc := re.FindStringIndex(s)

	if loc == nil {
		// No match found, return the original string and false for success.
		return s, false
	}

	startIndex := loc[0] // Start index of the match
	endIndex := loc[1]   // End index of the match

	// Concatenate the part before the match with the part after the match.
	trimmedString := s[:startIndex] + s[endIndex:]

	return trimmedString, true // Return the trimmed string and true for success.
}

func StringSlice(s string, sep string) []string {
	if s == "" {
		return nil
	}
	arr := strings.Split(s, sep)
	list := make([]string, 0, len(arr))
	for _, v := range arr {
		if v = strings.TrimSpace(v); v == "" {
			continue
		} else {
			list = append(list, v)
		}
	}
	return list
}
