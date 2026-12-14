package scan

import (
	"regexp"
	"strings"
)

// Field adalah satu kunci tingkat atas di frontmatter.
type Field struct {
	Key string
	// Value adalah nilai yang sudah dibersihkan: tanda kutip dibuang dan
	// block scalar (> atau |) digabung.
	Value string
	// Start dan End adalah indeks baris [Start, End) di frontmatter,
	// termasuk baris lanjutan milik field ini.
	Start, End int
}

var keyLine = regexp.MustCompile(`^([A-Za-z0-9_-]+):(?:\s+(.*))?\s*$`)

// ParseFields membaca kunci tingkat atas dari frontmatter YAML sederhana yang
// dipakai skill: scalar biasa, bertanda kutip, dan block scalar.
func ParseFields(fm string) []Field {
	lines := strings.Split(fm, "\n")
	var fields []Field
	for i := 0; i < len(lines); {
		m := keyLine.FindStringSubmatch(strings.TrimRight(lines[i], "\r"))
		if m == nil {
			i++
			continue
		}
		f := Field{Key: m[1], Start: i}
		rest := strings.TrimSpace(m[2])
		j := i + 1
		var cont []string
		for j < len(lines) {
			l := strings.TrimRight(lines[j], "\r")
			if strings.TrimSpace(l) != "" && l[0] != ' ' && l[0] != '\t' {
				break
			}
			cont = append(cont, strings.TrimSpace(l))
			j++
		}
		// Baris kosong di akhir bukan milik field ini.
		for len(cont) > 0 && cont[len(cont)-1] == "" {
			cont = cont[:len(cont)-1]
			j--
		}
		f.End = j
		f.Value = scalarValue(rest, cont)
		fields = append(fields, f)
		i = j
	}
	return fields
}

// FieldValue mengembalikan nilai kunci dan apakah kunci itu ada.
func FieldValue(fm, key string) (string, bool) {
	for _, f := range ParseFields(fm) {
		if strings.EqualFold(f.Key, key) {
			return f.Value, true
		}
	}
	return "", false
}

func scalarValue(rest string, cont []string) string {
	if rest != "" && (rest[0] == '>' || rest[0] == '|') {
		if rest[0] == '|' {
			return strings.TrimSpace(strings.Join(cont, "\n"))
		}
		return strings.Join(strings.Fields(strings.Join(cont, " ")), " ")
	}
	parts := append([]string{rest}, cont...)
	joined := strings.TrimSpace(strings.Join(strings.Fields(strings.Join(parts, " ")), " "))
	return unquote(joined)
}

func unquote(s string) string {
	if len(s) < 2 {
		return s
	}
	switch {
	case s[0] == '"' && s[len(s)-1] == '"':
		inner := s[1 : len(s)-1]
		return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(inner)
	case s[0] == '\'' && s[len(s)-1] == '\'':
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}
