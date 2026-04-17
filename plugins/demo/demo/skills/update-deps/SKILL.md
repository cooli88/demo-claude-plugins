---
name: update-deps
description: Updates Go module dependencies with full verification pipeline (get, tidy, fmt, lint, test). Runs autonomously — fixes breakage automatically.
user_invocable: true
---

# Skill: Update Go Dependencies

Automates updating all Go dependencies to their latest versions, running the verification pipeline, and automatically fixing any breakage.

## Step 0: Pre-flight Checks

1. **Check current branch** — run `git branch --show-current`. If on `main`, STOP and ask the user to switch to a feature branch.
2. **Check for uncommitted changes** — run `git status --porcelain`. If there are changes, WARN the user and ask whether to proceed.

These are the ONLY questions to ask. Everything else runs autonomously.

## Step 1: Update All Dependencies

No need to show available updates or ask which strategy to use — always update everything to latest.

```bash
go get -u ./...
go mod tidy
```

**Note**: Modules with `replace` directives (e.g., `../contracts2`) cannot be updated via `go get` — skip them.

## Step 2: Verification Pipeline

Run the full pipeline in order:

1. **Format code** — `task fmt`
2. **Lint** — `task lint`
3. **Build** — `task build`
4. **Run tests** — `task test`

## Step 3: Fix Breakage Automatically

If any verification step fails, DO NOT ask the user what to do. Instead:

1. Read the error output carefully
2. Diagnose the root cause (API changes, removed functions, renamed types, lint violations)
3. Fix the code to work with the new dependency versions
4. Re-run the full verification pipeline from step 2
5. Repeat until everything passes

If after several attempts a specific package update is truly unfixable, roll back ONLY that package to its previous version and document why. Then re-run the pipeline.

## Step 4: Report Results

Show a summary of what was updated:
- List of updated packages with old -> new versions (from `git diff go.mod`)
- Any fixes that were applied
- Any packages that had to be rolled back and why

## Step 5: Commit (Only When User Requests)

Do NOT auto-commit. When the user asks to commit:

```
update go dependencies

Updated packages:
- package/name: v1.2.3 -> v1.4.0
- other/package: v0.5.0 -> v0.6.1
```
