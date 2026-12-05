package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	coverpkg "golang.org/x/tools/cover"
)

var minCoverage = map[string]float64{
	"github.com/lysShub/reedsolomon-go":        85,
	"github.com/lysShub/reedsolomon-go/galois": 70,
	"github.com/lysShub/reedsolomon-go/matrix": 95,
}

func runTest(mergeDir, name string) bool {
	steps := [][]string{
		{"go", "test", "-coverprofile=cover.out", "./..."},
		{"go", "test", "-tags", "debug", "./..."},
	}
	for _, s := range steps {
		if err := run(mergeDir, s[0], s[1:]...); err != nil {
			fmt.Fprintf(os.Stderr, "step failed: %v: %v\n", s, err)
			return false
		}
	}

	body, pass := checkCover(filepath.Join(mergeDir, "cover.out"))
	emit("coverage", name, body)
	if !pass || os.Getenv("GITHUB_STEP_SUMMARY") != "" {
		fmt.Fprint(os.Stderr, body)
	}
	return pass
}

func checkCover(path string) (string, bool) {
	cov := loadCover(path)

	names := make([]string, 0, len(cov))
	for n := range cov {
		names = append(names, n)
	}
	sort.Strings(names)

	max := len("package")
	for _, n := range names {
		if len(n) > max {
			max = len(n)
		}
	}

	var b strings.Builder
	fail := false
	fmt.Fprintf(&b, "%-*s  %8s  %8s  %s\n", max, "package", "cover", "min", "result")
	for _, pkg := range names {
		v := cov[pkg]
		limit, ok := minCoverage[pkg]
		if !ok {
			fmt.Fprintf(&b, "%-*s  %7.2f%%  %8s  %s\n", max, pkg, v, "-", "MISSING")
			fail = true
			continue
		}
		status := "ok"
		if v < limit {
			status = "FAIL"
			fail = true
		}
		fmt.Fprintf(&b, "%-*s  %7.2f%%  %7.2f%%  %s\n", max, pkg, v, limit, status)
	}
	return b.String(), !fail
}

func loadCover(path string) map[string]float64 {
	profiles, err := coverpkg.ParseProfiles(path)
	if err != nil {
		panic(err)
	}

	type stat struct {
		covered int
		total   int
	}
	stats := make(map[string]*stat)
	for _, p := range profiles {
		pkg := p.FileName
		if slash := strings.LastIndexByte(pkg, '/'); slash >= 0 {
			pkg = pkg[:slash]
		}
		s := stats[pkg]
		if s == nil {
			s = &stat{}
			stats[pkg] = s
		}
		for _, b := range p.Blocks {
			s.total += b.NumStmt
			if b.Count > 0 {
				s.covered += b.NumStmt
			}
		}
	}
	m := make(map[string]float64, len(stats))
	for pkg, s := range stats {
		if s.total == 0 {
			m[pkg] = 100
			continue
		}
		m[pkg] = float64(s.covered) / float64(s.total) * 100
	}
	return m
}
