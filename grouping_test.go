// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package multierror

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestAppend_StillFlattensOneLevel locks the existing Append contract that
// append_test.go relies on: a *Error argument is spread one level, so the
// cited Append(original, Append(nil, ...)) call still has len == 3.
func TestAppend_StillFlattensOneLevel(t *testing.T) {
	original := &Error{Errors: []error{errors.New("foo")}}

	result := Append(original, Append(nil, errors.New("foo"), errors.New("bar")))
	if len(result.Errors) != 3 {
		t.Fatalf("expected Append to keep flattening, got len %d", len(result.Errors))
	}
}

// TestAppendGroup_PreservesGroupBoundary is the new capability: one *Error is
// kept as a single element of the parent slice instead of being spread, so the
// caller can ask how many errors that group (module/task) reported.
func TestAppendGroup_PreservesGroupBoundary(t *testing.T) {
	module := Append(nil, errors.New("module:1"), errors.New("module:2"))

	root := AppendGroup(nil, errors.New("top"), module)
	if len(root.Errors) != 2 {
		t.Fatalf("top-level len should be 2 (one plain error + one group), got %d", len(root.Errors))
	}
	if root.Errors[0].Error() != "top" {
		t.Fatalf("first element should be the plain error, got %q", root.Errors[0])
	}
	group, ok := root.Errors[1].(*Error)
	if !ok {
		t.Fatalf("second element should remain a *Error group, got %T", root.Errors[1])
	}
	if len(group.Errors) != 2 {
		t.Fatalf("the preserved group should still hold its 2 errors, got %d", len(group.Errors))
	}
	if got := len(group.Errors); got != 2 {
		t.Fatalf("caller should be able to count the module's errors: got %d", got)
	}

	// Appending onto an existing *Error mutates and returns the same pointer.
	base := &Error{Errors: []error{errors.New("base")}}
	returned := AppendGroup(base, group)
	if returned != base {
		t.Fatal("AppendGroup should return the same *Error it was given")
	}
	if len(base.Errors) != 2 {
		t.Fatalf("base should hold its own error plus the group, got len %d", len(base.Errors))
	}
	if _, ok := base.Errors[1].(*Error); !ok {
		t.Fatalf("base.Errors[1] should be the preserved group, got %T", base.Errors[1])
	}

	// Nil errors and typed-nil *Error arguments are ignored.
	var typedNil *Error
	withNils := AppendGroup(nil, nil, typedNil, errors.New("only"))
	if len(withNils.Errors) != 1 {
		t.Fatalf("nil arguments should be ignored, got len %d", len(withNils.Errors))
	}

	// A typed-nil first argument is initialized rather than panicking.
	var nilRoot *Error
	fromNil := AppendGroup(nilRoot, errors.New("x"))
	if fromNil == nil || len(fromNil.Errors) != 1 {
		t.Fatalf("typed-nil root should become a usable *Error, got %#v", fromNil)
	}
}

// TestAppendGroup_AndAppendCoexist shows the two entry points side by side:
// Append flattens the same group while AppendGroup retains it.
func TestAppendGroup_AndAppendCoexist(t *testing.T) {
	group := Append(nil, errors.New("g1"), errors.New("g2"))

	flat := Append(nil, group)
	if len(flat.Errors) != 2 {
		t.Fatalf("Append should flatten the group to 2 elements, got %d", len(flat.Errors))
	}

	grouped := AppendGroup(nil, group)
	if len(grouped.Errors) != 1 {
		t.Fatalf("AppendGroup should keep the group as 1 element, got %d", len(grouped.Errors))
	}
	if kept, ok := grouped.Errors[0].(*Error); !ok || len(kept.Errors) != 2 {
		t.Fatalf("AppendGroup should retain the intact group, got %#v", grouped.Errors[0])
	}
}

// TestListFormatFunc_LeafCountWithGroups verifies the header counts leaves
// across groups while the bullet list still formats the top-level slice
// directly, so nested groups stay visible in the output.
func TestListFormatFunc_LeafCountWithGroups(t *testing.T) {
	group := &Error{Errors: []error{errors.New("a1"), errors.New("a2")}}
	root := &Error{Errors: []error{errors.New("top"), group}}

	got := root.Error()
	if !strings.HasPrefix(got, "3 errors occurred:\n") {
		t.Fatalf("header should count the 3 leaves (top + 2 group), output:\n%s", got)
	}
	for _, want := range []string{"top", "a1", "a2", "2 errors occurred:"} {
		if !strings.Contains(got, want) {
			t.Fatalf("formatted output missing %q:\n%s", want, got)
		}
	}

	// A single top-level group with two leaves still reports the leaf count.
	singleGroup := (&Error{Errors: []error{group}}).Error()
	if !strings.HasPrefix(singleGroup, "2 errors occurred:\n") {
		t.Fatalf("single group should report 2 leaves, output:\n%s", singleGroup)
	}

	// Flat input keeps the classic byte-for-byte rendering.
	flat := ListFormatFunc([]error{errors.New("foo"), errors.New("bar")})
	wantFlat := "2 errors occurred:\n\t* foo\n\t* bar\n\n"
	if flat != wantFlat {
		t.Fatalf("flat formatting changed:\nwant %q\ngot  %q", wantFlat, flat)
	}

	// A single flat error keeps the singular rendering.
	single := ListFormatFunc([]error{errors.New("foo")})
	wantSingle := "1 error occurred:\n\t* foo\n\n"
	if single != wantSingle {
		t.Fatalf("singular formatting changed:\nwant %q\ngot  %q", wantSingle, single)
	}
}

// TestErrorOrNil_EmptyGroups fixes the case where an Error only contains empty
// groups: it has no leaves, so ErrorOrNil must return nil instead of an error
// that formats as "0 errors".
func TestErrorOrNil_EmptyGroups(t *testing.T) {
	var nilReceiver *Error
	if nilReceiver.ErrorOrNil() != nil {
		t.Fatal("nil *Error receiver should return nil")
	}

	onlyEmptyGroup := &Error{Errors: []error{&Error{}}}
	if v := onlyEmptyGroup.ErrorOrNil(); v != nil {
		t.Fatalf("an Error containing only an empty group should be nil, got %v", v)
	}

	deepEmpty := &Error{Errors: []error{&Error{Errors: []error{&Error{}}}}}
	if deepEmpty.ErrorOrNil() != nil {
		t.Fatal("an Error containing only nested empty groups should be nil")
	}

	real := errors.New("real leaf")
	withReal := &Error{Errors: []error{&Error{}, real}}
	v := withReal.ErrorOrNil()
	if v == nil {
		t.Fatal("an Error with a real leaf alongside an empty group should be non-nil")
	}
	if !errors.Is(v, real) {
		t.Fatal("the ErrorOrNil result must still reach the real leaf via errors.Is")
	}
}

// TestFlatten_PreservesErrorFormat ensures Flatten's new(Error) rebuild keeps
// the source custom formatter instead of silently dropping it on the round trip.
func TestFlatten_PreservesErrorFormat(t *testing.T) {
	custom := func([]error) string { return "custom-format-output" }
	original := &Error{
		Errors: []error{
			errors.New("one"),
			&Error{Errors: []error{
				errors.New("two"),
				&Error{Errors: []error{errors.New("three")}},
			}},
		},
		ErrorFormat: custom,
	}

	flattened, ok := Flatten(original).(*Error)
	if !ok {
		t.Fatalf("Flatten should return *Error, got %T", Flatten(original))
	}
	if flattened.ErrorFormat == nil {
		t.Fatal("the custom ErrorFormat should survive Flatten")
	}
	if got := flattened.Error(); got != "custom-format-output" {
		t.Fatalf("custom formatter should be used after Flatten, got %q", got)
	}
	if len(flattened.Errors) != 3 {
		t.Fatalf("Flatten should still merge every leaf into one slice, got len %d", len(flattened.Errors))
	}
}

// TestFlatten_TypedNil ensures a typed-nil *Error argument and typed-nil
// groups inside a slice do not panic and are treated as absent.
func TestFlatten_TypedNil(t *testing.T) {
	var typedNil *Error
	if got := Flatten(typedNil); got != nil {
		t.Fatalf("Flatten of a typed-nil *Error should return nil, got %#v", got)
	}

	withNilGroup := &Error{Errors: []error{errors.New("one"), typedNil}}
	flat := Flatten(withNilGroup).(*Error)
	if len(flat.Errors) != 1 || flat.Errors[0].Error() != "one" {
		t.Fatalf("typed-nil group element should be skipped, got %#v", flat.Errors)
	}
}

// TestGroup_PreservesTaskGroups exercises the concurrent write-back path: each
// goroutine returns a *Error describing one task, and Wait keeps those as
// separate grouped elements while counting all leaves.
func TestGroup_PreservesTaskGroups(t *testing.T) {
	var g Group
	task1 := Append(nil, errors.New("task1:a"), errors.New("task1:b"))
	task2 := Append(nil, errors.New("task2:a"), errors.New("task2:b"))
	g.Go(func() error { return task1 })
	g.Go(func() error { return task2 })
	g.Go(func() error { return errors.New("plain-task") })

	gErr := g.Wait()
	if gErr == nil {
		t.Fatal("Group.Wait should return a non-nil Error")
	}

	var groups int
	leafCount := 0
	for _, e := range gErr.Errors {
		if group, ok := e.(*Error); ok {
			groups++
			leafCount += countLeaves(group.Errors)
		} else {
			leafCount++
		}
	}
	if groups != 2 {
		t.Fatalf("expected 2 preserved task groups, got %d (top-level len %d)", groups, len(gErr.Errors))
	}
	if leafCount != 5 {
		t.Fatalf("expected 5 leaves across groups and plain error, got %d", leafCount)
	}

	output := gErr.Error()
	if !strings.HasPrefix(output, "5 errors occurred:\n") {
		t.Fatalf("Group output should count 5 leaves, output:\n%s", output)
	}
	for _, want := range []string{"task1:a", "task1:b", "task2:a", "task2:b", "plain-task"} {
		if !strings.Contains(output, want) {
			t.Fatalf("Group output missing %q:\n%s", want, output)
		}
	}
}

// TestGroup_ConcurrentWriteBackRace hammers the mutex-protected write-back with
// grouped task errors; run under -race in CI.
func TestGroup_ConcurrentWriteBackRace(t *testing.T) {
	var g Group
	const tasks = 32
	for i := 0; i < tasks; i++ {
		i := i
		g.Go(func() error {
			return Append(nil,
				fmt.Errorf("task %d: a", i),
				fmt.Errorf("task %d: b", i),
			)
		})
	}

	gErr := g.Wait()
	if gErr == nil {
		t.Fatal("expected accumulated errors")
	}
	if got := countLeaves(gErr.Errors); got != 2*tasks {
		t.Fatalf("expected %d leaves, got %d", 2*tasks, got)
	}
	if len(gErr.Errors) != tasks {
		t.Fatalf("each task group should remain one top-level element, got len %d", len(gErr.Errors))
	}
}

type groupedTypedError struct{}

func (*groupedTypedError) Error() string { return "typed-group-leaf" }

// TestErrorUnwrap_ThroughGroups pins the awkward Unwrap contract: the chain
// walks the top-level elements one step at a time and ends at nil (it must not
// recursively flatten groups at the chain layer), while errors.Is/As still
// reach leaves nested inside a group.
func TestErrorUnwrap_ThroughGroups(t *testing.T) {
	deep := errors.New("deep-leaf")
	group := &Error{Errors: []error{errors.New("g0"), deep, errors.New("g2")}}
	root := &Error{Errors: []error{errors.New("top0"), group, errors.New("top2")}}

	// The existing step-by-step top-level walk, exactly as TestErrorUnwrap does.
	var current error = root
	for i := 0; i < len(root.Errors); i++ {
		current = errors.Unwrap(current)
		if !errors.Is(current, root.Errors[i]) {
			t.Fatalf("step %d: unwrapped value does not match root.Errors[%d]", i, i)
		}
	}
	if errors.Unwrap(current) != nil {
		t.Fatal("the top-level walk must end with nil")
	}

	// The first Unwrap yields a chain with one entry per top-level element;
	// its tail is the next top-level slice, not a descent into the group.
	first := errors.Unwrap(root)
	chain0, ok := first.(chain)
	if !ok {
		t.Fatalf("expected Unwrap to return chain, got %T", first)
	}
	if len(chain0) != len(root.Errors) {
		t.Fatalf("chain should track %d top-level elements, got %d", len(root.Errors), len(chain0))
	}
	second := errors.Unwrap(chain0)
	chain1, ok := second.(chain)
	if !ok || len(chain1) != 2 {
		t.Fatalf("second chain step should be the 2-element tail, got %#v", second)
	}
	if chain1[0] != error(group) {
		t.Fatalf("the chain head at step two should be the group element, got %#v", chain1[0])
	}

	// errors.Is penetrates the preserved group to the leaf.
	if !errors.Is(root, deep) {
		t.Fatal("errors.Is must reach the leaf nested inside the group")
	}

	// errors.As penetrates groups and ordinary fmt wrapping alike.
	want := &groupedTypedError{}
	rootAs := &Error{Errors: []error{group, fmt.Errorf("outer wrap: %w", want)}}
	var got *groupedTypedError
	if !errors.As(rootAs, &got) || got != want {
		t.Fatalf("errors.As must reach the typed leaf, got %v want %v", got, want)
	}
}
