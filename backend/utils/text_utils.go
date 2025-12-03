package utils

import (
	"regexp"
	"strings"
	"unicode"
)

func SanitizeForDB(s string) string {
    s = strings.ReplaceAll(s, "\x00", "")

    var b strings.Builder
    for _, r := range s {
        if r == '\x00' {
            continue
        }
        if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
            continue
        }
        b.WriteRune(r)
    }

    cleaned := b.String()

    reSpace := regexp.MustCompile(`\s+`)
    cleaned = reSpace.ReplaceAllString(cleaned, " ")

    return strings.TrimSpace(cleaned)
}

func StripHTML(input string) string {
	re := regexp.MustCompile(`(?s)<[^>]*>`)
	withoutTags := re.ReplaceAllString(input, " ")

	reSpace := regexp.MustCompile(`&nbsp;`)
	withoutTags = reSpace.ReplaceAllString(withoutTags, " ")

	return NormalizeWhitespace(withoutTags)
}

func NormalizeWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	lastSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
		} else {
			b.WriteRune(r)
			lastSpace = false
		}
	}

	return strings.TrimSpace(b.String())
}

func ApproxTokenCount(s string) int {
	s = NormalizeWhitespace(s)
	if s == "" {
		return 0
	}
	words := strings.Fields(s)
	return len(words)
}

func SplitTextIntoChunks(text string, maxTokens int) []string {
	text = NormalizeWhitespace(text)
	if text == "" {
		return []string{}
	}

	words := strings.Fields(text)
	var chunks []string

	var current []string
	currentTokens := 0

	for _, w := range words {
		current = append(current, w)
		currentTokens++

		if currentTokens >= maxTokens {
			chunks = append(chunks, strings.Join(current, " "))
			current = nil
			currentTokens = 0
		}
	}

	if len(current) > 0 {
		chunks = append(chunks, strings.Join(current, " "))
	}

	return chunks
}
