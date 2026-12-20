package main

import (
	"fmt"
	"sort"
)

type Event struct {
	Package string `json:"package"`
	Test    string `json:"test"`
	Action  string `json:"action"`
}

type Input struct {
	Events []Event `json:"events"`
}

// Unstable spots Go tests that pass and fail in the same set of repeated runs.
func Unstable(in Input) ([]string, error) {
	var zero []string
	state := map[string]int{}
	for _, e := range in.Events {
		if e.Test == "" {
			continue
		}
		if e.Package == "" {
			return zero, fmt.Errorf("missing package for %s", e.Test)
		}
		key := e.Package + "::" + e.Test
		switch e.Action {
		case "pass":
			state[key] |= 1
		case "fail":
			state[key] |= 2
		}
	}
	out := []string{}
	for k, mask := range state {
		if mask == 3 {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out, nil
}
