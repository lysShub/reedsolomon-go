package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/tools/benchmark/parse"
)

type row struct {
	name    string
	delta   float64
	speed   float64
	ns      float64
	removed bool
}

func runBench(masterDir, mergeDir, name, benchtime string, threshold float64, maxRetry int) bool {
	const masterTxt, mergeTxt = "master.txt", "merge.txt"
	args := []string{"test", "-run=^$", "-bench=Benchmark", "-benchmem", "-count=1", "-benchtime=" + benchtime, "./..."}

	var lastBody string
	for attempt := 0; attempt <= maxRetry; attempt++ {
		var (
			body string
			over []string
			pass bool
		)

		if ok := func() bool {
			fmt.Println()
			fmt.Println()
			fmt.Printf("::group::bench attempt %d/%d\n", attempt+1, maxRetry+1)
			defer fmt.Println("::endgroup::")

			if err := runToFile(masterDir, masterTxt, "go", args...); err != nil {
				fmt.Fprintf(os.Stderr, "bench master failed: %v\n", err)
				return false
			}
			if err := runToFile(mergeDir, mergeTxt, "go", args...); err != nil {
				fmt.Fprintf(os.Stderr, "bench merge failed: %v\n", err)
				return false
			}

			body, over, pass = compareBench(masterTxt, mergeTxt, threshold)
			lastBody = body
			if len(over) > 0 {
				fmt.Println("\nover threshold:")
				for _, l := range over {
					fmt.Print(l)
				}
			}
			return true
		}(); !ok {
			return false
		}

		if pass {
			emit("bench", name, body)
			return true
		}
	}
	fmt.Fprint(os.Stderr, lastBody)
	return false
}

func compareBench(masterPath, mergePath string, threshold float64) (string, []string, bool) {
	master := load(masterPath)
	merge := load(mergePath)

	names := make(map[string]bool, len(master)+len(merge))
	for n := range master {
		names[n] = true
	}
	for n := range merge {
		names[n] = true
	}

	rows := make([]row, 0, len(names))
	for name := range names {
		mns, mOk := master[name]
		rns, rOk := merge[name]
		switch {
		case !mOk:
			rows = append(rows, row{name: name, delta: +100, speed: rns.mbps, ns: rns.ns})
		case !rOk:
			rows = append(rows, row{name: name, removed: true})
		default:
			rows = append(rows, row{name: name, delta: (mns.ns - rns.ns) / mns.ns * 100, speed: rns.mbps, ns: rns.ns})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].name < rows[j].name })

	max := 0
	for _, r := range rows {
		if len(r.name) > max {
			max = len(r.name)
		}
	}

	var (
		b    strings.Builder
		over []string
	)
	for _, r := range rows {
		delta := fmt.Sprintf("%+.2f%%", r.delta)
		if r.removed {
			delta = "removed"
		}
		line := fmt.Sprintf("%-*s  %12s  %s\n", max, r.name, formatMetric(r.speed, r.ns), delta)
		fmt.Fprint(&b, line)
		if !r.removed && r.delta < threshold {
			over = append(over, line)
		}
	}
	return b.String(), over, len(over) == 0
}

func formatMetric(speed, ns float64) string {
	switch {
	case speed > 0:
		return formatSpeed(speed)
	case ns > 0:
		return formatDuration(ns)
	default:
		return "-"
	}
}
func formatDuration(ns float64) string {
	switch {
	case ns >= 1e9:
		return fmt.Sprintf("%.2f s/op", ns/1e9)
	case ns >= 1e6:
		return fmt.Sprintf("%.2f ms/op", ns/1e6)
	case ns >= 1e3:
		return fmt.Sprintf("%.2f us/op", ns/1e3)
	default:
		return fmt.Sprintf("%.2f ns/op", ns)
	}
}
func formatSpeed(mbps float64) string {
	if mbps <= 0 {
		return "-"
	}
	b := mbps * 1e6 // B/s
	switch {
	case b >= 1e9:
		return fmt.Sprintf("%.1f GB/s", b/1e9)
	case b >= 1e6:
		return fmt.Sprintf("%.1f MB/s", b/1e6)
	case b >= 1e3:
		return fmt.Sprintf("%.1f KB/s", b/1e3)
	default:
		return fmt.Sprintf("%.1f B/s", b)
	}
}

type benchInfo struct {
	ns   float64
	mbps float64
}

func load(path string) map[string]benchInfo {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	s, err := parse.ParseSet(f)
	if err != nil {
		panic(err)
	}
	m := make(map[string]benchInfo)
	for name, bs := range s {
		if len(bs) > 0 {
			m[name] = benchInfo{bs[0].NsPerOp, bs[0].MBPerS}
		}
	}
	return m
}
