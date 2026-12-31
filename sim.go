package main

import (
	"fmt"
	"strings"
)

const maxOuts = 3

// Action represents a single plate-appearance outcome in an inning simulation.
type Action string

const (
	ActionSingle     Action = "1b"
	ActionDouble     Action = "2b"
	ActionTriple     Action = "3b"
	ActionHomeRun    Action = "hr"
	ActionWalk       Action = "bb"
	ActionHitByPitch Action = "hbp"
	ActionStrikeout  Action = "k"
	ActionOut        Action = "out"
)

// InningResult holds the state of a simulated half-inning.
// Bases tracks occupancy for 1st (index 0), 2nd (index 1), and 3rd (index 2).
type InningResult struct {
	Bases [3]bool
	Runs  int
	Hits  int
	Outs  int
}

// String formats the inning state for CLI output.
func (r InningResult) String() string {
	return fmt.Sprintf("Bases: %v  Outs: %d  Runs: %d  Hits: %d", r.Bases, r.Outs, r.Runs, r.Hits)
}

// SimulateInning replays a comma-separated sequence of play actions for a single
// half-inning. Processing stops immediately once 3 outs are recorded.
func SimulateInning(actions string) (InningResult, error) {
	var state InningResult
	if strings.TrimSpace(actions) == "" {
		return state, nil
	}

	pos := 0
	for raw := range strings.SplitSeq(actions, ",") {
		pos++
		action := Action(strings.ToLower(strings.TrimSpace(raw)))
		if err := applyAction(&state, action); err != nil {
			return InningResult{}, fmt.Errorf("position %d: %w", pos, err)
		}
		if state.Outs >= maxOuts {
			return state, nil
		}
	}

	return state, nil
}

func applyAction(state *InningResult, action Action) error {
	switch action {
	case ActionSingle:
		state.Hits++
		advanceOnHit(state, 1)
	case ActionDouble:
		state.Hits++
		advanceOnHit(state, 2)
	case ActionTriple:
		state.Hits++
		advanceOnHit(state, 3)
	case ActionHomeRun:
		state.Hits++
		advanceOnHit(state, 4)
	case ActionWalk, ActionHitByPitch:
		advanceOnWalk(state)
	case ActionStrikeout, ActionOut:
		state.Outs++
	default:
		return fmt.Errorf("unknown action %q", action)
	}
	return nil
}

func advanceOnHit(state *InningResult, basesToAdvance int) {
	for i := len(state.Bases) - 1; i >= 0; i-- {
		if !state.Bases[i] {
			continue
		}
		state.Bases[i] = false
		if dest := i + basesToAdvance; dest >= len(state.Bases) {
			state.Runs++
		} else {
			state.Bases[dest] = true
		}
	}

	if basesToAdvance > len(state.Bases) {
		state.Runs++
	} else if basesToAdvance >= 1 {
		state.Bases[basesToAdvance-1] = true
	}
}

// advanceOnWalk places the batter on 1st base and advances only forced runners.
func advanceOnWalk(state *InningResult) {
	for i := range state.Bases {
		if !state.Bases[i] {
			state.Bases[i] = true
			return
		}
	}
	// Bases were already loaded, so the runner on 3rd is forced home.
	state.Runs++
}
