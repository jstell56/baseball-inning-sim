package main

import (
	"bufio"
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestSimulateInning(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    InningResult
		wantErr bool
	}{
		{
			name:  "empty input",
			input: "",
			want:  InningResult{},
		},
		{
			name:  "whitespace only",
			input: "   \t  ",
			want:  InningResult{},
		},
		{
			name:  "single",
			input: "1b",
			want:  InningResult{Bases: [3]bool{true, false, false}, Hits: 1},
		},
		{
			name:  "double",
			input: "2b",
			want:  InningResult{Bases: [3]bool{false, true, false}, Hits: 1},
		},
		{
			name:  "triple",
			input: "3b",
			want:  InningResult{Bases: [3]bool{false, false, true}, Hits: 1},
		},
		{
			name:  "solo home run",
			input: "hr",
			want:  InningResult{Bases: [3]bool{false, false, false}, Runs: 1, Hits: 1},
		},
		{
			name:  "grand slam",
			input: "1b,bb,hbp,hr",
			want:  InningResult{Bases: [3]bool{false, false, false}, Runs: 4, Hits: 2},
		},
		{
			name:  "walk does not force runner on second",
			input: "2b,bb",
			want:  InningResult{Bases: [3]bool{true, true, false}, Hits: 1},
		},
		{
			name:  "walk does not force runner on third",
			input: "3b,bb",
			want:  InningResult{Bases: [3]bool{true, false, true}, Hits: 1},
		},
		{
			name:  "single scores runner from third",
			input: "3b,1b",
			want:  InningResult{Bases: [3]bool{true, false, false}, Runs: 1, Hits: 2},
		},
		{
			name:  "walk with runners on first and third loads bases",
			input: "3b,bb,hbp",
			want:  InningResult{Bases: [3]bool{true, true, true}, Hits: 1},
		},
		{
			name:  "bases loaded walk scores run",
			input: "1b,bb,hbp,bb",
			want:  InningResult{Bases: [3]bool{true, true, true}, Runs: 1, Hits: 1},
		},
		{
			name:  "double scores runners on second and third",
			input: "2b,1b,2b",
			want:  InningResult{Bases: [3]bool{false, true, true}, Runs: 1, Hits: 3},
		},
		{
			name:  "triple clears bases",
			input: "1b,2b,3b",
			want:  InningResult{Bases: [3]bool{false, false, true}, Runs: 2, Hits: 3},
		},
		{
			name:  "three outs end inning and ignore subsequent plays",
			input: "1b,k,out,2b,out,hr,hr",
			want:  InningResult{Bases: [3]bool{false, true, true}, Outs: 3, Hits: 2},
		},
		{
			name:  "case insensitive and trimmed whitespace",
			input: " 1B , Bb , 2b , K , HR , Out , OUT ",
			want:  InningResult{Bases: [3]bool{false, false, false}, Outs: 3, Runs: 4, Hits: 3},
		},
		{
			name:    "unknown action returns error",
			input:   "1b,bogus,out",
			wantErr: true,
		},
		{
			name:    "empty token between commas returns error",
			input:   "1b,,2b",
			wantErr: true,
		},
		{
			name:    "trailing comma returns error",
			input:   "1b,",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := SimulateInning(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("SimulateInning(%q) expected error, got nil (result: %+v)", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("SimulateInning(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("SimulateInning(%q) = %+v, want %+v", tc.input, got, tc.want)
			}
		})
	}
}

func TestInningResultString(t *testing.T) {
	t.Parallel()

	r := InningResult{
		Bases: [3]bool{true, false, true},
		Outs:  2,
		Runs:  3,
		Hits:  4,
	}
	want := "Bases: [true false true]  Outs: 2  Runs: 3  Hits: 4"
	if got := r.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestRunCLI(t *testing.T) {
	t.Parallel()

	t.Run("valid multiline input skips blank lines", func(t *testing.T) {
		t.Parallel()

		input := "1b,hr,out,k,out\n\n   \n2b,bb\n"
		var stdout, stderr bytes.Buffer

		if err := run(strings.NewReader(input), &stdout, &stderr); err != nil {
			t.Fatalf("run() unexpected error: %v (stderr: %s)", err, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got %q", stderr.String())
		}

		want := strings.Join([]string{
			"Bases: [false false false]  Outs: 3  Runs: 2  Hits: 2",
			"Bases: [true true false]  Outs: 0  Runs: 0  Hits: 1",
		}, "\n") + "\n"
		if stdout.String() != want {
			t.Fatalf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("invalid line reports to stderr and returns error", func(t *testing.T) {
		t.Parallel()

		input := "1b,invalid\n2b\n"
		var stdout, stderr bytes.Buffer

		err := run(strings.NewReader(input), &stdout, &stderr)
		if err == nil {
			t.Fatal("expected error for invalid line, got nil")
		}
		if !strings.Contains(stderr.String(), "line 1:") {
			t.Fatalf("expected line number in stderr, got %q", stderr.String())
		}
		if !strings.Contains(stdout.String(), "Bases: [false true false]") {
			t.Fatalf("expected valid subsequent line to still be processed, got stdout %q", stdout.String())
		}
	})

	t.Run("oversized line is rejected cleanly", func(t *testing.T) {
		t.Parallel()

		oversized := strings.Repeat("1b,", maxInputLineBytes/2)
		var stdout, stderr bytes.Buffer

		err := run(strings.NewReader(oversized), &stdout, &stderr)
		if !errors.Is(err, bufio.ErrTooLong) {
			t.Fatalf("expected bufio.ErrTooLong, got %v", err)
		}
		if !strings.Contains(stderr.String(), "reading standard input:") {
			t.Fatalf("expected scanner error on stderr, got %q", stderr.String())
		}
	})
}

func FuzzSimulateInning(f *testing.F) {
	f.Add("")
	f.Add("1b,2b,3b,hr,bb,hbp,k,out")
	f.Add("1b, ,invalid,hr")
	f.Add("out,out,out,hr")

	f.Fuzz(func(t *testing.T, input string) {
		res, err := SimulateInning(input)
		if err != nil {
			return
		}
		if res.Outs < 0 || res.Outs > maxOuts {
			t.Fatalf("outs out of range: %d", res.Outs)
		}
		if res.Runs < 0 || res.Hits < 0 {
			t.Fatalf("negative stats: %+v", res)
		}
	})
}
