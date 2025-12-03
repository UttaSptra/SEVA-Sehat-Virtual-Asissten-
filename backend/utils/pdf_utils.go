package utils

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"

	"rsc.io/pdf"
)

func ExtractTextFromPDFFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return ExtractTextFromPDFBytes(data)
}

func ExtractTextFromPDFBytes(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	numPages := r.NumPage()

	for pageNum := 1; pageNum <= numPages; pageNum++ {
		page := r.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		content := page.Content()

		for _, t := range content.Text {
			if t.S != "" {
				cleaned := cleanPDFText(t.S)
				if cleaned != "" {
					builder.WriteString(cleaned)
					builder.WriteString("\n")
				}
			}
		}
	}

	result := NormalizeWhitespace(builder.String())
    result = SanitizeForDB(result)

    if len(strings.TrimSpace(result)) == 0 {
        result = fmt.Sprintf("PDF text could not be extracted (%d pages).", numPages)
    }

	return result, nil
}

func cleanPDFText(s string) string {
	s = strings.ReplaceAll(s, "\\(", "(")
	s = strings.ReplaceAll(s, "\\)", ")")
	s = strings.ReplaceAll(s, "\\n", " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
