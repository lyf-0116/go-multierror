// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package multierror

import (
	"fmt"
	"strings"
)

// ErrorFormatFunc is a function callback that is called by Error to
// turn the list of errors into a string.
type ErrorFormatFunc func([]error) string

// ListFormatFunc is a basic formatter that outputs the number of errors
// that occurred along with a bullet point list of the errors.
func ListFormatFunc(es []error) string {
	// The header count is the number of leaf errors: nested *Error groups
	// are descended into so a grouped multierror counts every error it holds,
	// not one per group element. The bullet list still renders the slice
	// passed to the formatter directly, which keeps the grouping visible.
	count := countLeaves(es)
	noun := "errors"
	if count == 1 {
		noun = "error"
	}

	points := make([]string, len(es))
	for i, err := range es {
		points[i] = fmt.Sprintf("* %s", err)
	}

	return fmt.Sprintf(
		"%d %s occurred:\n\t%s\n\n",
		count, noun, strings.Join(points, "\n\t"))
}

// countLeaves returns the number of non-nil leaf errors in errs. A *Error
// element is counted by recursively counting its Errors, so a group contributes
// the number of errors it actually contains rather than a single element. A nil
// error or a typed-nil *Error contributes nothing.
func countLeaves(errs []error) int {
	count := 0
	for _, err := range errs {
		if err == nil {
			continue
		}
		if group, ok := err.(*Error); ok {
			if group != nil {
				count += countLeaves(group.Errors)
			}
			continue
		}
		count++
	}
	return count
}
