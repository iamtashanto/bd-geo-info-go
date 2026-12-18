package bdgeoinfo

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

func foldName(value string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r >= '\u0980' && r <= '\u09ff':
			return r
		default:
			return -1
		}
	}, strings.ToLower(norm.NFKC.String(value)))
}

// NormalizeLocationQuery normalizes a query for bilingual matching.
func NormalizeLocationQuery(value string) string {
	return strings.ReplaceAll(foldName(value), "য", "য়")
}

func alias(value string) string {
	normalized := NormalizeLocationQuery(value)
	switch normalized {
	case "bhully":
		return "bhulli"
	case "ভুল্লী":
		return "ভূল্লী"
	case "barishal":
		return "barisal"
	case "chittagong", "chattogram":
		return "chattagram"
	case "comilla":
		return "cumilla"
	case "jessore":
		return "jashore"
	default:
		return normalized
	}
}
