# Changelog

This file follows [Keep a Changelog](https://keepachangelog.com/) and [Semantic Versioning](https://semver.org/).

## 0.1.0

First release.

### Added

- `DD(command, opts...)` parses and executes one TSO/E-style `ALLOCATE` or `FREE` command through SVC 99. `Parse` and `Command.Run` expose the generated `Request` and `TextUnit` values before execution.
- TSO/E command syntax support: command names and unique-prefix abbreviations, keyword aliases, apostrophe quoting with doubled apostrophes, nested parentheses, `/* */` comments, data set members, and parenthesized value lists.
- ALLOCATE keyword coverage for data set status, DCB attributes, space and allocation units, dispositions, volumes and units, SMS classes, SYSOUT options, tape options, z/OS UNIX paths, encryption key labels, and miscellaneous options.
- FREE keyword coverage for DD names, data set names, PATH, `ALL`, overrides for disposition, SYSOUT class, destination, HOLD/NOHOLD, SPIN, and PATHDISP.
- TSO/E defaults for status and disposition, named and unnamed `NEW` data sets, automatic DD names, `REUSE` retry, multi-data-set allocation plus verb 03 concatenation, and `FREE ALL` through verb 07 information retrieval.
- SVC 99 parameter list builder: S99RB, S99RBX with version 1 so SMS reason codes and return-variable errors are available, text unit pointer list, text units, and a 72-byte save area in one `__malloc31` block below 2 GB. All pointers are four-byte big-endian 31-bit addresses.
- Go assembly wrapper in `svc99_zos_s390x.s` that preserves Go `g`, R14, and R15 and issues `SYSCALL $99`. IBM-1047 EBCDIC conversion in Go with no cgo.
- Version constant `dynalloc.Version`.
- Unit tests for the parser, text unit encoding, SVC 99 image layout, and result readback. z/OS integration tests for DUMMY, temporary, named cataloged, concatenated, reused, and z/OS UNIX path allocations, free by DD name and data set name, `FREE ALL`, and failure codes.

### Known limits

- `ALTFILE` and `USING` on ALLOCATE and `ATTRLIST` and `OUTDES` on FREE are rejected because they are TSO session or SVC 109 objects, not SVC 99 resources.
- `FREE ALL` skips allocations marked in-use, matching TSO/E behavior.
- PATH allocations omit DALPERMA and remove-in-use because DALPATH restricts accompanying keys.
- `TRTCH` accepts `COMP` and `NOCOMP` but maps only the primary technique byte.
