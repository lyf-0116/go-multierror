// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package multierror

// Flatten flattens the given error, merging any *Errors together into
// a single *Error.
func Flatten(err error) error {
	// If it isn't an *Error, just return the error as-is
	original, ok := err.(*Error)
	if !ok {
		return err
	}
	// A typed-nil *Error reaches the *Error assertion; treat it as no error
	// instead of dereferencing the nil receiver below.
	if original == nil {
		return nil
	}

	// Otherwise, make the result and flatten away!
	// Carry the formatter over so a custom ErrorFormat survives the round
	// trip through Flatten instead of falling back to the list format.
	flatErr := &Error{ErrorFormat: original.ErrorFormat}
	flatten(original, flatErr)
	return flatErr
}

func flatten(err error, flatErr *Error) {
	switch err := err.(type) {
	case *Error:
		// A typed-nil *Error can appear as an element; it has no errors.
		if err == nil {
			return
		}
		for _, e := range err.Errors {
			flatten(e, flatErr)
		}
	default:
		if err != nil {
			flatErr.Errors = append(flatErr.Errors, err)
		}
	}
}
