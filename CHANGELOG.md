## Unreleased

### Added

- `AppendGroup`, a non-flattening counterpart to `Append` that keeps each
  `*Error` argument as one grouped element so module/task boundaries survive
  accumulation; `Group` writes goroutine errors back through it. The default
  list formatter counts leaf errors across groups, `ErrorOrNil` treats an
  `Error` containing only empty groups as empty, and `Flatten` preserves a
  custom `ErrorFormat` across the rebuild.

### Improvements

### Changes

### Fixed

### Security
