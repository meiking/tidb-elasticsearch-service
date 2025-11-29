package utils

import (
	"errors"
	"strings"
	"unicode"
)

// ExtractDBTableIndex parses input string in `dbname.tablename.indexname` format
// Core Rules:
// 1. Mandatory segments: dbname (1st), tablename (2nd); Optional segment: indexname (3rd)
// 2. Segment constraints:
//   - A segment with special characters MUST be wrapped in backticks (“ ` “)
//   - Special characters: Any character except letters (a-zA-Z), digits (0-9), and underscore (_)
//   - Backticks are only used for escaping special characters (no redundant backticks)
//
// 3. Separator: Dot (`.`) separates segments (dots inside backticks are treated as normal characters)
// 4. Invalid scenarios:
//   - <2 or >3 segments (dbname + tablename are required, indexname is optional)
//   - Segment with special characters not wrapped in backticks
//   - Empty/whitespace-only input or segments
func ExtractDBTableIndex(input string) (dbname, tablename, indexname string, err error) {
	// Step 1: Basic validation - input cannot be empty/whitespace-only
	trimmedInput := strings.TrimSpace(input)
	if trimmedInput == "" {
		return "", "", "", errors.New("invalid input: empty or whitespace-only")
	}

	// Step 2: Define helper - check if a character is a special character
	isSpecialChar := func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '_'
	}

	// Step 3: Split input by backticks (process escaped segments first)
	parts := strings.Split(input, "`")
	var (
		segments  []string // Final parsed segments (dbname, tablename, [indexname])
		isWrapped []bool   // Track if each segment was wrapped in backticks (for validation)
	)

	// Step 4: Process split parts (alternates between non-wrapped and wrapped content)
	for i, part := range parts {
		trimmedPart := strings.TrimSpace(part)
		if trimmedPart == "" {
			continue
		}

		// Case A: Odd index → wrapped in backticks (complete segment, no split)
		if i%2 == 1 {
			segments = append(segments, trimmedPart)
			isWrapped = append(isWrapped, true)
		} else {
			// Case B: Even index → non-wrapped content (split by dot as segment separator)
			subSegments := strings.Split(trimmedPart, ".")
			for _, subSeg := range subSegments {
				trimmedSubSeg := strings.TrimSpace(subSeg)
				if trimmedSubSeg == "" {
					continue
				}
				segments = append(segments, trimmedSubSeg)
				isWrapped = append(isWrapped, false)
			}
		}
	}

	// Step 5: Validate segment count (must be 2 or 3)
	if len(segments) < 2 {
		return "", "", "", errors.New("insufficient segments: required dbname.tablename (indexname optional)")
	}
	if len(segments) > 3 {
		return "", "", "", errors.New("too many segments: maximum 3 (dbname.tablename.indexname)")
	}

	// Step 6: Validate each segment (special characters must be wrapped in backticks)
	for idx, seg := range segments {
		// Check if segment contains special characters
		hasSpecial := strings.ContainsFunc(seg, isSpecialChar)
		// If has special characters but not wrapped → invalid
		if hasSpecial && !isWrapped[idx] {
			return "", "", "", errors.New(
				"invalid segment: special characters require backtick wrapping (segment: " + seg + ")",
			)
		}
	}

	// Step 7: Extract results (map segments to dbname, tablename, indexname)
	dbname = segments[0]
	tablename = segments[1]
	if len(segments) == 3 {
		indexname = segments[2]
	}

	// Step 8: Final edge-case validation (segments cannot be empty after processing)
	if dbname == "" {
		return "", "", "", errors.New("parsing failed: dbname is empty")
	}
	if tablename == "" {
		return "", "", "", errors.New("parsing failed: tablename is empty")
	}

	return dbname, tablename, indexname, nil
}
