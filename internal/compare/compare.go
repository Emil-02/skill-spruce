// Package compare membandingkan kualitas dua versi kumpulan skill.
package compare

import (
	"sort"

	"github.com/Emil-02/skill-spruce/internal/config"
	"github.com/Emil-02/skill-spruce/internal/rules"
	"github.com/Emil-02/skill-spruce/internal/scan"
	"github.com/Emil-02/skill-spruce/internal/score"
)

type Side struct {
	Label string `json:"label"`
	Score int    `json:"score"`
	Grade string `json:"grade"`
	Files int    `json:"files"`
}

// RuleChange adalah aturan yang statusnya berubah antara dua versi.
type RuleChange struct {
	ID       string          `json:"id"`
	Severity config.Severity `json:"severity"`
	Old      string          `json:"old"`
	New      string          `json:"new"`
	Worse    bool            `json:"worse"`
	File     string          `json:"file,omitempty"`
	Message  string          `json:"message,omitempty"`
}

// FileChange adalah file yang skornya berubah, baru, atau dihapus.
// Old nil berarti file baru; New nil berarti file dihapus.
type FileChange struct {
	Path string `json:"path"`
	Old  *int   `json:"old"`
	New  *int   `json:"new"`
}

type Result struct {
	Old   Side         `json:"old"`
	New   Side         `json:"new"`
	Delta int          `json:"delta"`
	Rules []RuleChange `json:"rules"`
	Files []FileChange `json:"files"`
	// Regression bernilai true bila skor total turun, ada aturan yang memburuk,
	// atau ada file yang skornya turun.
	Regression bool `json:"regression"`
}

var statusRank = map[string]int{"skip": 0, "pass": 1, "warn": 2, "fail": 3}

func Compare(oldLabel string, oldDocs []scan.Document, newLabel string, newDocs []scan.Document, active []rules.Rule) Result {
	oldRep := score.Evaluate(oldDocs, active)
	newRep := score.Evaluate(newDocs, active)
	res := Result{
		Old:   Side{Label: oldLabel, Score: oldRep.Score, Grade: oldRep.Grade, Files: len(oldDocs)},
		New:   Side{Label: newLabel, Score: newRep.Score, Grade: newRep.Grade, Files: len(newDocs)},
		Delta: newRep.Score - oldRep.Score,
		Rules: []RuleChange{},
		Files: []FileChange{},
	}

	oldByID := map[string]rules.Result{}
	for _, r := range oldRep.Results {
		oldByID[r.ID] = r
	}
	newByID := map[string]rules.Result{}
	for _, r := range newRep.Results {
		newByID[r.ID] = r
	}
	for _, rule := range active {
		o, n := status(oldByID, rule.ID()), status(newByID, rule.ID())
		if o == n {
			continue
		}
		change := RuleChange{ID: rule.ID(), Severity: rule.Severity(), Old: o, New: n, Worse: statusRank[n] > statusRank[o]}
		src := newByID[rule.ID()]
		if !change.Worse {
			src = oldByID[rule.ID()]
		}
		change.File, change.Message = src.File, src.Message
		res.Rules = append(res.Rules, change)
		if change.Worse {
			res.Regression = true
		}
	}

	oldScores := perFile(oldDocs, active)
	newScores := perFile(newDocs, active)
	paths := map[string]bool{}
	for p := range oldScores {
		paths[p] = true
	}
	for p := range newScores {
		paths[p] = true
	}
	sorted := make([]string, 0, len(paths))
	for p := range paths {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)
	for _, p := range sorted {
		o, hasOld := oldScores[p]
		n, hasNew := newScores[p]
		if hasOld && hasNew && o == n {
			continue
		}
		fc := FileChange{Path: p}
		if hasOld {
			fc.Old = &o
		}
		if hasNew {
			fc.New = &n
		}
		if hasOld && hasNew && n < o {
			res.Regression = true
		}
		res.Files = append(res.Files, fc)
	}
	if res.Delta < 0 {
		res.Regression = true
	}
	return res
}

func status(m map[string]rules.Result, id string) string {
	if r, ok := m[id]; ok {
		return r.Status
	}
	return "skip"
}

func perFile(docs []scan.Document, active []rules.Rule) map[string]int {
	out := map[string]int{}
	for _, d := range docs {
		out[d.Path] = score.Evaluate([]scan.Document{d}, active).Score
	}
	return out
}
