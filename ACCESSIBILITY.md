# Accessibility Statement

## Commitment

`wol` aims to be accessible and usable by everyone, including users who rely on assistive technologies such as screen readers, braille displays, or keyboard-only workflows.

## Accessible Design Practices

As a command-line interface (CLI) tool, `wol` follows these practices:

- **Plain-text output**: Output does not rely on ANSI color codes, animations, spinners, or cursor manipulation, making it compatible with screen readers and log redirection.
- **Clear streams and exit codes**: Normal output is written to `stdout`, errors are written to `stderr` with descriptive messages, and exit codes clearly indicate success (`0`) or failure (non-zero).
- **Non-interactive operation**: All commands (`add`, `list`, `remove`, `config`, and sending magic packets) work strictly via command-line arguments and flags without requiring interactive prompts.
- **Human-readable configuration**: Targets are stored in a standard plain-text TOML file (`config.toml`) that can be edited with any accessible text editor.

## Supported Environments

- Windows 10 / 11 (Windows Terminal, PowerShell, Command Prompt)
- Any terminal environment supported by Go 1.24+

## Known Limitations

- CLI help text and error messages are currently provided in English only (Japanese documentation is available in [README.ja.md](README.ja.md)).
- `wol list` formats targets as a space-aligned table, which may be verbose in some screen readers.

## Reporting Accessibility Barriers

If you encounter any accessibility barriers or have suggestions for improvement, please open an issue on [GitHub Issues](https://github.com/yufunagi/wol-cli/issues).
