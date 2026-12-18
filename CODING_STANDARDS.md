# Coding standards

Rules a reviewer checks that no tool enforces. `gofmt`, `go vet`, misspell (US) and the rest of CI cover the mechanical ones.

## Spec

- A change to behavior that `docs/spec.md` describes updates `docs/spec.md` in the same diff, and the README wherever it describes that behavior.

## Code

- The step functions behind How and Huh (`input`, `menu`, `explain`, `command`) return the exit code, and each maps `huh.ErrUserAborted` to 130 itself.
- Fields that play the same role get the same treatment: defaults applied at the same depth, the same naming, the same validation. A field that must differ says why in a comment at its declaration, as `API.model` does.

## Tests

- **What makes a good test**: it drives How or Huh the way a user or the shell does and asserts on what the user sees: stdout, stderr text, exit code, the command that ran, files written. Tests never assert on internal structure. Plumbing tests need no network and no secrets, so fork PRs run all of them.
- Which seam tests what: `docs/spec.md`, "Testing Decisions".
