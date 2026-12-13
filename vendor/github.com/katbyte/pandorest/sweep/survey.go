package sweep

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/katbyte/pandorest/definitions"
)

// Survey is what a survey of a real server found, read by read, in the order the service lists them.
type Survey struct {
	Name  string
	Reads []SurveyRead
}

// SurveyRead is what one read of a survey came to. Problems are what the model cannot hold of what the server sent: a value of
// the wrong kind, a place it drops, a date no layout reads, an enum value it does not list. Untyped are the keys the server sent
// that the document does not declare, as Model.key and where in the answer: not wrong, not typed yet. A place the document leaves free-form takes
// anything and is neither. Note says what a read answered when that proves nothing (nothing, or a refusal), and Skipped why it
// was not called.
type SurveyRead struct {
	Name     string
	Key      string
	Skipped  string
	Note     string
	Problems []string
	Untyped  []string
}

// Survey calls every read of the service once, as Run does, but for pointing at a real server rather than a test one: no
// testing.T, no fixtures or cases needed, nothing it finds a failure. A read named in skip, or skipped by its case, is not called;
// one that needs an argument the fixtures do not give is noted and not called; one refused or answering nothing is noted. It
// answers an error only for a sweep without the service's definitions and client.
func (s Sweep) Survey(ctx context.Context, skip map[string]string) (Survey, error) {
	if s.Definitions == nil || s.Client == nil || (s.StatusCode == nil && !s.calls()) {
		return Survey{}, errors.New("a survey needs the service's definitions, its client and the base client's StatusCode")
	}

	out := Survey{Name: s.Definitions.Name}
	for _, op := range s.Definitions.Operations() {
		if isRead(op) {
			out.Reads = append(out.Reads, s.surveyRead(ctx, op, skip))
		}
	}

	return out, nil
}

// surveyRead calls one read for a survey and sorts what came back.
func (s Sweep) surveyRead(ctx context.Context, op *definitions.Operation, skip map[string]string) SurveyRead {
	r := SurveyRead{Name: op.Name, Key: op.Key()}
	c := s.Cases[op.Name]
	if why := cmp.Or(skip[op.Name], c.Skip); why != "" {
		r.Skipped = why

		return r
	}

	ctx, cancel := context.WithTimeout(ctx, cmp.Or(s.Timeout, DefaultTimeout))
	defer cancel()
	ctx, hangUp := context.WithCancel(ctx)
	defer hangUp()

	args, err := s.arguments(ctx, op, c)
	if err != nil {
		r.Skipped = err.Error()

		return r
	}

	a, err := s.call(ctx, hangUp, op, args, nil)
	switch {
	case a.undecoded && len(a.misfits) > 0:
		for _, place := range a.misfits {
			r.Problems = append(r.Problems, "a value of the wrong kind at "+place)
		}
	case a.undecoded:
		r.Problems = append(r.Problems, fmt.Sprintf("the model cannot read the answer: %v", err))
	case err != nil:
		r.Note = fmt.Sprintf("refused: %v", err)
	case a.empty:
		r.Note = "answered nothing"
	}
	for _, d := range a.dropped {
		r.Problems = append(r.Problems, "the model drops what the server sent at "+d)
	}
	for _, u := range a.unread {
		r.Problems = append(r.Problems, "a date no layout reads at "+u)
	}
	for _, u := range a.unknown {
		r.Problems = append(r.Problems, "a value its enum does not list at "+u)
	}
	for _, key := range a.undeclared {
		r.Untyped = append(r.Untyped, key+" at "+a.undeclaredAt[key])
	}

	return r
}

// String is the survey as lines to read: a line of counts, then each read with problems, each with keys not typed yet, each noted
// and each not called.
func (v Survey) String() string {
	var problems, untyped, noted, skipped []string
	for _, r := range v.Reads {
		switch {
		case r.Skipped != "":
			skipped = append(skipped, fmt.Sprintf("not called: %s: %s", r.Key, r.Skipped))
		case r.Note != "":
			noted = append(noted, fmt.Sprintf("noted: %s: %s", r.Key, r.Note))
		}
		if len(r.Problems) > 0 {
			problems = append(problems, fmt.Sprintf("problem: %s: %s", r.Key, strings.Join(r.Problems, "; ")))
		}
		if len(r.Untyped) > 0 {
			untyped = append(untyped, fmt.Sprintf("not typed yet: %s: %s", r.Key, named(r.Untyped)))
		}
	}

	counts := fmt.Sprintf("%s: %d reads, %d called, %d with problems, %d with keys not typed yet", v.Name, len(v.Reads), len(v.Reads)-len(skipped), len(problems), len(untyped))

	return strings.Join(slices.Concat([]string{counts}, problems, untyped, noted, skipped), "\n")
}
