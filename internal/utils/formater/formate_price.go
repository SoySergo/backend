package formater

import "strings"

// FormatPrice formats a numeric string by inserting spaces every 3 digits from the end
// and adds a currency symbol (defaults to € if empty)
func FormatPrice(raw string, currency string) string {
	if currency == "" {
		currency = "€"
	}

	// Удалим все пробелы на входе на случай, если передана строка с форматированием
	raw = strings.ReplaceAll(raw, " ", "")
	n := len(raw)
	if n <= 3 {
		return raw + " " + currency
	}

	var b strings.Builder
	remain := n % 3
	if remain > 0 {
		b.WriteString(raw[:remain])
		if n > remain {
			b.WriteString(" ")
		}
	}

	for i := remain; i < n; i += 3 {
		b.WriteString(raw[i : i+3])
		if i+3 < n {
			b.WriteString(" ")
		}
	}

	b.WriteString(" ")
	b.WriteString(currency)

	return b.String()
}
