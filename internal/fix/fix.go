// Package fix menyusun usulan perbaikan otomatis untuk frontmatter dan
// deskripsi SKILL.md. Paket ini tidak menulis file; pemanggil yang memutuskan.
package fix

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"github.com/Emil-02/skill-spruce/internal/rules"
	"github.com/Emil-02/skill-spruce/internal/scan"
)

// Enabled menandai aturan mana yang boleh diperbaiki.
type Enabled struct {
	Frontmatter bool
	Description bool
}

// Result adalah usulan untuk satu file.
type Result struct {
	After string
	// Notes menjelaskan perubahan yang diusulkan.
	Notes []string
	// Manual berisi masalah yang tidak bisa diperbaiki otomatis.
	Manual []string
}

// Propose menyusun perbaikan untuk isi SKILL.md. dirName adalah nama folder
// skill, dipakai sebagai name bila field itu belum ada atau kosong.
func Propose(raw, dirName string, en Enabled) Result {
	res := Result{After: raw}
	if !en.Frontmatter && !en.Description {
		return res
	}

	bom := ""
	if strings.HasPrefix(raw, "\uFEFF") {
		bom, raw = "\uFEFF", strings.TrimPrefix(raw, "\uFEFF")
	}
	crlf := strings.Contains(raw, "\r\n")
	text := strings.ReplaceAll(raw, "\r\n", "\n")

	fmLines, body, hasFM := split(text)
	fm := strings.Join(fmLines, "\n")
	info := describe(body, dirName)

	var nameField, descField scan.Field
	var hasName, hasDesc bool
	for _, f := range scan.ParseFields(fm) {
		switch strings.ToLower(f.Key) {
		case "name":
			nameField, hasName = f, true
		case "description":
			descField, hasDesc = f, true
		}
	}
	needName := en.Frontmatter && strings.TrimSpace(nameField.Value) == ""
	needDesc := en.Frontmatter && strings.TrimSpace(descField.Value) == ""
	if en.Description {
		doc := scan.Document{Kind: "skill", Frontmatter: fm, Body: body}
		needDesc = needDesc || (rules.Description{}).Run(context.Background(), doc).Status != "pass"
	}

	newDesc := ""
	if needDesc {
		cand := improve(descField.Value, info)
		if cand != strings.TrimSpace(descField.Value) && len(cand) >= rules.MinDescription {
			newDesc = cand
		} else {
			res.Manual = append(res.Manual, "deskripsi perlu ditulis manual: jelaskan apa yang dilakukan skill dan kapan dipakai")
		}
	}
	if !needName && newDesc == "" {
		return res
	}

	if !hasFM {
		var lines []string
		if needName {
			lines = append(lines, "name: "+info.name)
			res.Notes = append(res.Notes, "menambahkan frontmatter dengan name: "+info.name)
		}
		if newDesc != "" {
			lines = append(lines, descriptionLines(newDesc)...)
			res.Notes = append(res.Notes, "menambahkan description dari judul dan paragraf pertama")
		}
		res.After = bom + withEOL(crlf, "---\n"+strings.Join(lines, "\n")+"\n---\n"+text)
		return res
	}

	type edit struct {
		start, end int
		lines      []string
	}
	var edits []edit
	if newDesc != "" {
		at := 0
		if hasName {
			at = nameField.End
		}
		switch {
		case hasDesc:
			edits = append(edits, edit{descField.Start, descField.End, descriptionLines(newDesc)})
			res.Notes = append(res.Notes, describeDescChange(descField.Value, newDesc))
		default:
			edits = append(edits, edit{at, at, descriptionLines(newDesc)})
			res.Notes = append(res.Notes, "menambahkan description dari judul dan paragraf pertama")
		}
	}
	if needName {
		if hasName {
			edits = append(edits, edit{nameField.Start, nameField.End, []string{"name: " + info.name}})
			res.Notes = append(res.Notes, "mengisi name yang kosong: "+info.name)
		} else {
			edits = append(edits, edit{0, 0, []string{"name: " + info.name}})
			res.Notes = append(res.Notes, "menambahkan name: "+info.name)
		}
	}
	// Terapkan dari posisi terbesar agar indeks edit lain tetap berlaku. Untuk
	// posisi sama, urutan semula dipertahankan sehingga name berada di atas.
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	lines := append([]string(nil), fmLines...)
	for _, e := range edits {
		tail := append([]string(nil), lines[e.end:]...)
		lines = append(append(lines[:e.start], e.lines...), tail...)
	}
	res.After = bom + withEOL(crlf, "---\n"+strings.Join(lines, "\n")+"\n---\n"+body)
	return res
}

func withEOL(crlf bool, text string) string {
	if crlf {
		return strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

func describeDescChange(old, updated string) string {
	switch {
	case strings.TrimSpace(old) == "":
		return "mengisi description yang kosong"
	case rules.IsPlaceholder(old):
		return "mengganti description placeholder"
	case !rules.HasTrigger(old) && rules.HasTrigger(updated):
		return "menambahkan kalimat pemicu ke description"
	default:
		return "melengkapi description yang terlalu pendek"
	}
}

// split memisahkan baris frontmatter dari isi. Isi dikembalikan apa adanya.
func split(text string) ([]string, string, bool) {
	if !strings.HasPrefix(text, "---\n") {
		return nil, text, false
	}
	rest := strings.TrimPrefix(text, "---\n")
	var lines []string
	for {
		i := strings.IndexByte(rest, '\n')
		line := rest
		if i >= 0 {
			line = rest[:i]
		}
		if strings.TrimSpace(line) == "---" {
			if i < 0 {
				return lines, "", true
			}
			return lines, rest[i+1:], true
		}
		if i < 0 {
			return nil, text, false
		}
		lines = append(lines, line)
		rest = rest[i+1:]
	}
}

type docInfo struct {
	name, title, para string
	english           bool
}

func (d docInfo) trigger() string {
	topic := d.title
	if topic == "" {
		topic = strings.ReplaceAll(d.name, "-", " ")
	}
	topic = lowerFirst(strings.TrimRight(topic, ".:!?"))
	if d.english {
		return "Use this skill when working on " + topic + "."
	}
	return "Gunakan skill ini saat bekerja dengan " + topic + "."
}

func improve(current string, info docInfo) string {
	cur := strings.Join(strings.Fields(current), " ")
	if rules.IsPlaceholder(cur) {
		cur = ""
	}
	var parts []string
	if cur != "" {
		parts = append(parts, sentence(cur))
	}
	short := len(strings.Join(parts, " ")) < rules.MinDescription
	if short && info.para != "" && !strings.Contains(strings.ToLower(cur), strings.ToLower(info.para)) {
		parts = append(parts, sentence(info.para))
	}
	if !rules.HasTrigger(strings.Join(parts, " ")) {
		parts = append(parts, info.trigger())
	}
	return strings.Join(parts, " ")
}

var (
	heading  = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*\s*$`)
	listItem = regexp.MustCompile(`^\s*([-*+]|\d+[.)])\s`)
	mdLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	nonSlug  = regexp.MustCompile(`[^a-z0-9]+`)
	sentEnd  = regexp.MustCompile(`[.!?](\s|$)`)
	idWords  = []string{"yang", "dan", "untuk", "dengan", "ini", "jangan", "saat", "atau", "dari", "tidak"}
	enWords  = []string{"the", "and", "for", "with", "this", "when", "you", "not", "use", "from"}
)

const (
	maxPara = 200
	maxName = 64
)

func describe(body, dirName string) docInfo {
	var info docInfo
	inFence := false
	var para []string
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			if len(para) > 0 {
				break
			}
			continue
		}
		if inFence {
			continue
		}
		if m := heading.FindStringSubmatch(t); m != nil {
			if info.title == "" {
				info.title = clean(m[1])
			}
			if len(para) > 0 {
				break
			}
			continue
		}
		if t == "" || listItem.MatchString(line) || strings.HasPrefix(t, "|") || strings.HasPrefix(t, "<") {
			if len(para) > 0 {
				break
			}
			continue
		}
		para = append(para, strings.TrimSpace(strings.TrimPrefix(t, ">")))
	}
	info.para = firstSentence(clean(strings.Join(para, " ")))
	info.english = countWords(body, enWords) > countWords(body, idWords)
	for _, candidate := range []string{dirName, info.title, "skill"} {
		if info.name = slug(candidate); info.name != "" {
			break
		}
	}
	return info
}

func clean(s string) string {
	s = mdLink.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("**", "", "__", "", "`", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func firstSentence(s string) string {
	if loc := sentEnd.FindStringIndex(s); loc != nil {
		s = s[:loc[0]+1]
	}
	if len(s) <= maxPara {
		return s
	}
	cut := strings.LastIndexByte(s[:maxPara], ' ')
	if cut <= 0 {
		cut = maxPara
	}
	return strings.TrimRight(s[:cut], ",;:")
}

func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	s = strings.ToUpper(s[:1]) + s[1:]
	if !strings.ContainsAny(s[len(s)-1:], ".!?") {
		s += "."
	}
	return s
}

func lowerFirst(s string) string {
	if len(s) < 2 || strings.ToUpper(s[:2]) == s[:2] {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func slug(s string) string {
	s = strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > maxName {
		s = strings.TrimRight(s[:maxName], "-")
	}
	return s
}

func countWords(text string, words []string) int {
	set := map[string]bool{}
	for _, w := range words {
		set[w] = true
	}
	n := 0
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if set[w] {
			n++
		}
	}
	return n
}

// descriptionLines menulis description sebagai scalar biasa bila pendek dan
// aman, atau sebagai folded block scalar agar tidak perlu escape.
func descriptionLines(desc string) []string {
	if len(desc) <= 70 && plainSafe(desc) {
		return []string{"description: " + desc}
	}
	lines := []string{"description: >"}
	cur := ""
	for _, w := range strings.Fields(desc) {
		if cur != "" && len(cur)+1+len(w) > 76 {
			lines = append(lines, "  "+cur)
			cur = ""
		}
		if cur != "" {
			cur += " "
		}
		cur += w
	}
	return append(lines, "  "+cur)
}

func plainSafe(s string) bool {
	if s == "" || strings.Contains(s, ": ") || strings.Contains(s, " #") || strings.HasSuffix(s, ":") {
		return false
	}
	return !strings.ContainsAny(s[:1], "-?:,[]{}#&*!|>'\"%@`")
}
