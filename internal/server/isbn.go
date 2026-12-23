package server

import "strings"

// normalizeISBN returns a valid ISBN-13 from user input (ISBN-10 or ISBN-13, with or
// without hyphens/spaces), or "" if the input is not a valid ISBN.
func normalizeISBN(in string) string {
	var digits []byte
	for i := 0; i < len(in); i++ {
		c := in[i]
		switch {
		case c >= '0' && c <= '9':
			digits = append(digits, c)
		case (c == 'x' || c == 'X') && i == len(in)-1 && len(digits) == 9:
			digits = append(digits, 'X')
		case c == '-' || c == ' ':
		default:
			return ""
		}
	}
	switch len(digits) {
	case 13:
		if isbn13Check(string(digits[:12])) != digits[12] {
			return ""
		}
		return string(digits)
	case 10:
		sum := 0
		for i := 0; i < 10; i++ {
			v := int(digits[i] - '0')
			if digits[i] == 'X' {
				if i != 9 {
					return ""
				}
				v = 10
			}
			sum += v * (10 - i)
		}
		if sum%11 != 0 {
			return ""
		}
		body := "978" + string(digits[:9])
		return body + string(isbn13Check(body))
	}
	return ""
}

func isbn13Check(first12 string) byte {
	sum := 0
	for i := 0; i < 12; i++ {
		d := int(first12[i] - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return byte('0' + (10-sum%10)%10)
}

func cleanLang(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
