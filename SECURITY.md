# Security policy

JobWatch runs locally, binds to `127.0.0.1` and stores data in a single
SQLite file. Relevant report classes include source scraping and parsing
(untrusted HTML, RSS, JSON), URL metadata extraction, PDF handling, the
local HTTP API and the SQLite schema and migrations.

## Supported versions

Only the latest tagged release receives fixes. There are no maintained
older branches.

## Reporting a vulnerability

Do not open a public issue. Use GitHub's private vulnerability reporting:

https://github.com/stepbeta/jobwatch/security/advisories/new

Include the affected version, reproduction steps and impact. Reports are
handled on a best-effort basis; this is a single-maintainer project with
no bug bounty.
