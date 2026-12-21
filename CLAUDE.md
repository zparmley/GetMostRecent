## Build log

At the start of every session, read `BuildLogGuidelines.md` in full, then
`BuildLog.md`, and follow the `Agent Workflow` section of the guidelines.

## Public open source repository

This repository is public and released under the MIT License (`LICENSE`).
Treat every commit as published to the world and impossible to retract. Check
these rules before every commit:

- **No secrets**: Never commit credentials, API keys, tokens, private keys,
  `.env` files, or any other secret. This includes test fixtures, examples,
  comments, and the build log. If a secret reaches a commit, stop and tell the
  human immediately; removing the file in a later commit does not remove the
  secret from history.
- **No private data**: Do not commit personal data, private email addresses,
  internal hostnames, or machine-specific absolute paths (for example, a home
  directory path).
- **License compatibility**: Add a dependency, a code snippet, or an asset
  (image, font, data file) only if its license is compatible with the MIT
  License. Record the license of each new dependency in the build log entry.
  When the license is unknown or unclear, do not add the item; ask the human.
- **Prefer no dependency**: The code currently uses only the Go standard
  library. Ask the human before you add the first third-party dependency.
- **Review the diff**: Read the full staged diff before every commit, and
  check it against these rules.
