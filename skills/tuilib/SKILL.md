---
name: tuilib
description: Build or change a terminal UI with tuilib (github.com/jsdrews/tuilib), using the knowledge bundle that ships with each tuilib version. Use when a Go project imports tuilib, when asked for a TUI built on tuilib, or when working in the tuilib repo itself.
---

# tuilib

tuilib ships an OKF knowledge bundle, `kb/`, in every version from v0.50.0. Use
the edition that matches the code you are writing.

## 1. Find the edition

Take the first that applies:

1. **In the tuilib repo** (`go.mod` says `module github.com/jsdrews/tuilib`): `./kb`.
2. **In a project that requires tuilib:**

   ```sh
   echo "$(go list -m -f '{{.Dir}}' github.com/jsdrews/tuilib)/kb"
   ```

   If `go list` fails, the module isn't downloaded yet: run `go mod download
   github.com/jsdrews/tuilib` and try again.
3. **A new project:** add the dependency first (`go get
   github.com/jsdrews/tuilib@latest`, and tell the user you added it), then use 2.
4. **Only a knowledge aggregate is available** (`$KB_AGGREGATE`, see the
   `kb-use` skill): its tuilib bundle is a copy of tuilib's `main`. Good for
   questions; before writing code against a project, use 2.

If the directory has no `kb/`, the version predates the bundle. Read
`AGENTS.md` and `CONTEXT.md` in the same module directory instead, and use `go
doc github.com/jsdrews/tuilib/pkg/<name>` for the API.

## 2. Read it

Open `index.md` in that directory and follow its **Using this bundle**
section. It says what to read before writing code, how to grep instead of
reading indexes, and when to trust the code over the bundle. Don't read whole
directories.

## 3. Say what you used

Cite concept paths (`rules/rule-4-…md`) when they shaped a decision. When the
code contradicts a concept, follow the code and tell the user which concept is
wrong; the fix belongs in the tuilib sources, not in `kb/`.
