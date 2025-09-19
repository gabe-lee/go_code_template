package main

import (
	"slices"
)

type BFlag uint8

const (
	BF_BEGIN BFlag = 1 << iota
	BF_ALPHA
	BF_NUMBER
	BF_UNDERSCORE
	BF_SYMBOL_NO_UNDER
	BF_NEWLINE
	BF_SPACE
	BF_INVALID
)

var BYTE_FLAGS [256]BFlag = func() [256]BFlag {
	var table [256]BFlag
	for i := range 256 {
		b := byte(i)
		var f BFlag
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') {
			f |= BF_ALPHA
		}
		if b >= '0' && b <= '9' {
			f |= BF_NUMBER
		}
		if b == '_' {
			f |= BF_UNDERSCORE
		}
		if (b >= '!' && b <= '/') || (b >= ':' && b <= '@') || (b >= '[' && b <= '^') || (b == '`') || (b >= '{' && b <= '~') {
			f |= BF_SYMBOL_NO_UNDER
		}
		if b == '\n' || b == '\r' {
			f |= BF_NEWLINE
		}
		if b == ' ' || b == '\t' {
			f |= BF_SPACE
		}
		if f == 0 {
			f = BF_INVALID
		}
	}
	return table
}()

const (
	MAX_PATTERN_LEN = 10
)

type Pattern struct {
	bytes [MAX_PATTERN_LEN]byte
	size  uint8
	id    PatternID
}

type PatternChecker struct {
	partialMatches  []uint8
	completeMatches []uint8
	possibleMatches []Pattern
	current         [MAX_PATTERN_LEN]byte
	currentLen      uint8
	validPrefixes   BFlag
}

func (rb *PatternChecker) Push(b byte) (patID PatternID, match bool, canContinue bool, remaining []byte) {
	current := rb.current[:rb.currentLen]
	current = append(current, b)
	rb.currentLen += 1
	if BYTE_FLAGS[b] & rb.validPrefixes == 0 {
		canContinue = false
	}
	for len(rb.current) > 0 {
		lastIndex := rb.currentLen - 1
		if len(rb.partialMatches) == 0 {
			for i, p := range rb.possibleMatches {
				if p.bytes[0] == rb.current[0] {
					if len(p.bytes) == 1 {
						rb.completeMatches = append(rb.completeMatches, uint8(i))
					} else {
						rb.partialMatches = append(rb.partialMatches, uint8(i))
					}
				}
			}
		} else {
			for i, ii := range rb.partialMatches {
				p := rb.possibleMatches[ii]
				if p.bytes[lastIndex] == b {
					if rb.currentLen == p.size {
						rb.partialMatches = slices.Delete(rb.partialMatches, i, i+1)
						rb.completeMatches = append(rb.completeMatches, ii)
					}
				} else {
					rb.partialMatches = slices.Delete(rb.partialMatches, i, i+1)
				}
			}
		}
		if len(rb.partialMatches) == 0 {
			if len(rb.completeMatches) > 0 {
				var finalPattern Pattern
				for _, ii := range rb.completeMatches {
					p := rb.possibleMatches[ii]
					if p.size > finalPattern.size {
						finalPattern = p
					}
				}
				patID = finalPattern.id
				match = true
				rb.partialMatches = rb.partialMatches[:0]
				rb.completeMatches = rb.completeMatches[:0]
				current = slices.Delete(current, 0, int(finalPattern.size))
				rb.currentLen = uint8(len(current))
				return
			} else {
				current = slices.Delete(current, 0, 1)
				rb.currentLen -= 1
			}
		}
	}
	rb.currentLen = uint8(len(current))
	return
}

func (rb *PatternChecker) SetPossiblePatterns(patterns []Pattern) {
	rb.possibleMatches = patterns
	rb.partialMatches = rb.partialMatches[:0]
	rb.completeMatches = rb.completeMatches[:0]
}

func (rb *PatternChecker) Reset() {
	rb.possibleMatches = nil
	rb.partialMatches = rb.partialMatches[:0]
	rb.completeMatches = rb.completeMatches[:0]
	rb.currentLen = 0
}

type PatternID uint8

const (
	PAT_NEWLINE PatternID = iota
	PAT_SINGLE_COMMENT
	PAT_MULTI_COMMENT
)

const (
	PAT_GROUP_COMMAND uint8 = iota
)

var PATTERNS = [...][]Pattern{
	PAT_GROUP_COMMAND: []Pattern{},
}

type CommentMatcher struct {
	singlePattern []byte
	multiPattern  []byte
}
