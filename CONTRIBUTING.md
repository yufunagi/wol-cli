# Contributing to wol

Thank you for your interest in contributing to `wol`!

## Development Setup

- Go 1.24 or later
- No external Go module dependencies are used; please keep the project standard-library only unless discussed in an issue first.

## Workflow

1. Fork the repository and create a new branch from `main`:
   ```powershell
   git checkout -b feat/your-feature
   ```
2. Make your changes and add/update unit tests as needed.
3. Run checks locally:
   ```powershell
   go vet ./...
   go test -v ./...
   go build -o wol.exe .
   ```
4. Ensure no personal information (real MAC addresses, local config files, built binaries) is staged.
5. Open a Pull Request against `main` using the PR template.

## Reporting Bugs & Requesting Features

Please use the provided GitHub Issue templates for bug reports and feature requests.
