// Package romaji ports the Hepburn conversion used by BackupManager.
// Modified 2026-12-02 from Pykakasi 2.3.0, copyright 2011-2021 Hiroshi Miura.
// SPDX-License-Identifier: GPL-3.0-or-later
// See NOTICE and COPYING; the pinned reference source lives in this repository at evidence/pykakasi/,
// and the two generators that produce the embedded dictionary and the case fixture are beside it
// (evidence/export_kakasi.py, evidence/gen_romaji.py - both run against the pinned library inside the
// application's Docker container on host javrename).
package romaji

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"unicode"
)

//go:embed data.json.gz
var compressed []byte
var once sync.Once
var tables dictionary
var loadErr error

type reading struct {
	yomi   string
	before []string
}
type word struct {
	text     string
	readings []reading
}

func (w *word) UnmarshalJSON(raw []byte) error {
	var tuple []json.RawMessage
	if err := json.Unmarshal(raw, &tuple); err != nil {
		return err
	}
	if len(tuple) != 2 {
		return fmt.Errorf("invalid kanwa word")
	}
	if err := json.Unmarshal(tuple[0], &w.text); err != nil {
		return err
	}
	var rows [][]json.RawMessage
	if err := json.Unmarshal(tuple[1], &rows); err != nil {
		return err
	}
	for _, row := range rows {
		if len(row) != 2 {
			return fmt.Errorf("invalid kanwa reading")
		}
		var r reading
		if err := json.Unmarshal(row[0], &r.yomi); err != nil {
			return err
		}
		if err := json.Unmarshal(row[1], &r.before); err != nil {
			return err
		}
		w.readings = append(w.readings, r)
	}
	return nil
}

type dictionary struct {
	Kanwa      map[rune][]word
	Itaiji     map[rune]*string
	Hira, Half map[string]string
	Symbols    map[rune]string
	HiraMax    int `json:"hira_max"`
}

func initialize() {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		loadErr = err
		return
	}
	defer r.Close()
	loadErr = json.NewDecoder(r).Decode(&tables)
}
func kana(c rune) bool {
	return c > 0x30a0 && c < 0x30fd || c > 0xff65 && c < 0xff9f || c >= 0x1b164 && c <= 0x1b167
}
func hira(c rune) bool { return c > 0x3040 && c < 0x3097 || c >= 0x1b150 && c <= 0x1b152 }
func symbol(c rune) bool {
	// Pykakasi's greece_Rho is 0x30a1; retain its broad region predicate.
	return c >= 0x3000 && c <= 0x3020 || c >= 0x3030 && c <= 0x303f || c >= 0x391 && c <= 0x30a1 || c >= 0x30a3 && c <= 0x3a9 || c >= 0x3b1 && c <= 0x3c9 || c >= 0x410 && c <= 0x44f || c >= 0xff01 && c <= 0xff1a || c >= 0xa1 && c <= 0xff || c >= 0xff20 && c <= 0xff5e || c == 0x451 || c == 0x401
}

const longs = "ー―−ｰ"
const ends = ")]!,.,、。？０＞＜"

func (k *dictionary) katakanaToHira(text []rune) []rune {
	result := []rune{}
	i := 0
	for i < len(text) {
		limit := min(i+32, len(text))
		window := text[i:limit]
		converted := []rune{}
		consumed := 0
		for x := 0; x < len(window); {
			c := window[x]
			switch {
			case c >= 0x1b164 && c < 0x1b167:
				converted = append(converted, c-0x14)
				x++
				consumed++
			case c == 0x1b167:
				converted = append(converted, 'ん')
				x++
				consumed++
			case c > 0x30a0 && c < 0x30f7:
				converted = append(converted, c-0x60)
				x++
				consumed++
			case c >= 0x30f7 && c < 0x30fd:
				converted = append(converted, c)
				x++
				consumed++
			case c > 0xff65 && c < 0xff9f:
				found := false
				for _, n := range []int{2, 1} {
					if value, ok := k.Half[string(window[x:min(x+n, len(window))])]; ok {
						r := []rune(value)
						if len(r) == 1 {
							c = r[0]
							if c != 0x309b {
								c -= 0x60
							}
							converted = append(converted, c)
						}
						x += n
						consumed += n
						found = true
						break
					}
				}
				if !found {
					x++
					consumed++
				}
			default:
				x = len(window)
			}
		}
		if consumed > 0 {
			result = append(result, converted...)
			i += consumed
		} else {
			result = append(result, text[i])
			i++
		}
	}
	return result
}
func (k *dictionary) hepburn(text string) string {
	input := k.katakanaToHira([]rune(text))
	converted := []rune{}
	for i := 0; i < len(input); {
		best := ""
		consumed := 0
		for n := 1; n <= min(k.HiraMax, min(32, len(input)-i)); n++ {
			if value, ok := k.Hira[string(input[i:i+n])]; ok {
				best = value
				consumed = n
			}
		}
		if consumed > 0 {
			converted = append(converted, []rune(best)...)
			i += consumed
		} else {
			converted = append(converted, input[i])
			i++
		}
	}
	out := []rune{}
	for _, c := range converted {
		if value := k.Symbols[c]; value != "" {
			out = append(out, []rune(value)...)
		} else if strings.ContainsRune(longs, c) {
			if len(out) > 0 {
				out = append(out, out[len(out)-1])
			} else {
				out = append(out, '-')
			}
		} else {
			out = append(out, c)
		}
	}
	return string(out)
}
func (k *dictionary) kanji(input []rune, before string) (string, int, error) {
	translated := []rune{}
	for _, c := range input {
		if value, ok := k.Itaiji[c]; ok {
			if value != nil {
				translated = append(translated, []rune(*value)...)
			}
		} else {
			translated = append(translated, c)
		}
	}
	if len(translated) == 0 {
		return "", 0, fmt.Errorf("Pykakasi kanji translation produced empty text")
	}
	vs := len(input) - len(translated)
	table := k.Kanwa[translated[0]]
	if table == nil {
		return "", 0, nil
	}
	best, maxLength := "", 0
	text := string(translated)
	for _, word := range table {
		length := len([]rune(word.text))
		if length <= maxLength || !strings.HasPrefix(text, word.text) {
			continue
		}
		for _, r := range word.readings {
			allowed := r.before == nil
			for _, b := range r.before {
				if b == before {
					allowed = true
					break
				}
			}
			if allowed {
				best = r.yomi
				maxLength = length
				break
			}
		}
	}
	for range vs {
		if maxLength > len(input) {
			break
		}
		ti, ii := maxLength-1, maxLength-1
		if ti < 0 {
			ti += len(translated)
		}
		if ii < 0 {
			ii += len(input)
		}
		if ti < 0 || ti >= len(translated) || ii < 0 || ii >= len(input) {
			return "", 0, fmt.Errorf("Pykakasi variation adjustment index out of range")
		}
		if translated[ti] != input[ii] {
			maxLength++
		} else if maxLength < vs+len(translated) && maxLength < len(input) && variation(input[maxLength]) {
			maxLength++
		}
	}
	return best, maxLength, nil
}

// Preserve the source's 0x0E1EF upper bound: its supplementary range is empty.
func variation(c rune) bool { return c >= 0xe0100 && c <= 0x0e1ef || c >= 0xfe00 && c <= 0xfe02 }

// Segments keeps the source's word boundaries, including its unknown-character
// buffer behavior. Safe joins these with spaces before sanitizing GitHub names.
func Segments(text string) ([]string, error) {
	once.Do(initialize)
	if loadErr != nil {
		return nil, loadErr
	}
	if text == "" {
		return []string{""}, nil
	}
	input := []rune(text)
	original, readingText := "", ""
	result := []string{}
	i, previous := 0, 1
	flush := func() {
		if original != "" {
			result = append(result, tables.hepburn(readingText))
		}
	}
	for i < len(input) {
		c := input[i]
		action := 6
		switch {
		case strings.ContainsRune(ends, c):
			previous = 4
			action = 5
		case strings.ContainsRune(longs, c):
			action = 4
		case kana(c):
			action = 5
			if previous == 2 {
				action = 4
			}
			previous = 2
		case hira(c):
			action = 5
			if previous == 3 {
				action = 4
			}
			previous = 3
		case c >= 0x20 && c < 0x7f:
			action = 5
			if previous == 5 {
				action = 4
			}
			previous = 5
		case symbol(c):
			action = 5
			if previous == 4 {
				action = 1
			}
			previous = 4
		default:
			_, variant := tables.Itaiji[c]
			if c >= 0x3400 && c < 0xe000 || variant {
				flush()
				reading, length, err := tables.kanji(input[i:], original)
				if err != nil {
					return nil, err
				}
				previous = 1
				if length > 0 {
					end := min(i+length, len(input))
					original = string(input[i:end])
					readingText = reading
					i += length
					action = 6
				} else {
					original = string(c)
					readingText = ""
					i++
					action = 2
				}
			} else if c >= 0xf000 && c <= 0xfffd || c >= 0x10000 && c <= 0x10fffd {
				previous = 4
				flush()
				i++
				action = 6
			} else {
				flush()
				result = append(result, tables.hepburn(""))
				i++
				action = 6
			}
		}
		switch action {
		case 1:
			flush()
			result = append(result, tables.hepburn(string(input[i])))
			original = ""
			readingText = ""
			i++
		case 2:
			flush()
			original = ""
			readingText = ""
			i++
		case 4:
			original += string(input[i])
			readingText += string(input[i])
			i++
		case 5:
			flush()
			original = string(input[i])
			readingText = string(input[i])
			i++
		}
	}
	flush()
	return result, nil
}
func Safe(text string) (string, error) {
	segments, err := Segments(text)
	if err != nil {
		return "", err
	}
	text = strings.Join(segments, " ")
	text = strings.Join(strings.FieldsFunc(text, func(c rune) bool { return unicode.IsSpace(c) || c >= 0x1c && c <= 0x1f }), "-")
	text = strings.ToLower(text)
	var out strings.Builder
	lastDash := false
	for _, c := range text {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			out.WriteRune(c)
			lastDash = false
		} else if c == '-' && !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(out.String(), "-"), nil
}
