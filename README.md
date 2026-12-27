# go-dynalloc

`go-dynalloc` is a pure Go package for z/OS dynamic allocation through SVC 99 (DYNALLOC). It parses TSO/E style `ALLOCATE` and `FREE` commands with their keywords, aliases, abbreviations, comments, and parenthesized values. The parser builds the SVC 99 request block, request block extension, text unit pointer list, and text units in below-the-bar storage. A small Go assembly wrapper issues the supervisor call with `SYSCALL $99`.

The package does not use cgo and does not call BPXWDYN. All addresses passed to SVC 99 are four-byte 31-bit addresses in a block obtained from `__malloc31`, so every parameter list structure stays below the 2 GB bar.

## Requirements

- Go on z/OS (`GOOS=zos`, `GOARCH=s390x`) to run SVC 99 calls.
- Linux and other platforms can build and run the parser, text unit encoders, and SVC 99 image layout tests. `Command.Run` returns `ErrUnsupported` on non-z/OS platforms.

## Status

Version 0.1.0. See [CHANGELOG.md](CHANGELOG.md).

Linux unit tests cover the parser, text unit encoders, SVC 99 image layout, and result readback. z/OS tests on pok56 exercise real SVC 99 allocation and free calls for DUMMY, temporary, named cataloged, concatenated, reused, and z/OS UNIX path resources, plus `FREE ALL` and SVC 99 error reporting.

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/ccw-1/go-dynalloc"
)

func main() {
	res, err := dynalloc.DD(
		"allocate da('CCW999.DUMPS') space(1200,50) cyl " +
			"RECFM(F,B,S) lrecl(4160) blksize(4160) storclas(DUMPS) new")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("dd=%s dsn=%s vol=%s dsorg=%04x\n",
		res.DDName, res.DSName, res.Volume, res.DSOrg)

	if _, err := dynalloc.DD("free fi(" + res.DDName + ") delete"); err != nil {
		log.Fatal(err)
	}
}
```

`DD` parses and executes one command. `Parse` returns a `Command` without issuing SVC 99. Each `Command` exposes the generated `Requests` slice, so a caller can inspect or test the text units before running the command.

```go
cmd, err := dynalloc.Parse("free fi(MYDD) delete")
if err != nil {
	return err
}
res, err := cmd.Run()
```

## Options

| Option | Effect |
|---|---|
| `WithPrefix(prefix)` | Adds the TSO user prefix to unquoted data set names. Quoted names are used as written. The default is no prefix. |
| `WithDDNameGenerator(func() string)` | Replaces the generator for automatic DD names (`FILE(*)`, omitted `FILE`, and temporary DD names for data set concatenation). The default produces `DYN00001`, `DYN00002`, and so on. |

## Command syntax

The parser accepts command names `ALLOCATE` (also `ALLOC`, `ALC`, and unique prefixes of at least three characters) and `FREE` (also unique prefixes of at least three characters). Keywords are case insensitive. A keyword can be spelled in full, written as one of the common aliases (`DA`, `DS`, `DSN`, `DSNAME`, `FI`, `F`, `FILE`, `DDNAME`, `VOL`, `SP`, `CYL`, `TRK`, `BLK`, `AVB`, `RLSE`, `UNT`, and so on), or abbreviated to a unique prefix.

The scanner supports apostrophe quoting with doubled apostrophes, nested parentheses, and TSO comments that start with `/*`. An unclosed comment extends to the end of the input string. A value with a member suffix, such as `DA('USER1.DATA(MEM1)')`, becomes DALDSNAM plus DALMEMBR. `DA(*)` becomes a terminal allocation with DALTERM.

Supported `ALLOCATE` keywords cover:

- Data set selection and status: `DATASET`/`DSNAME`, `FILE`/`DDNAME`, `DUMMY`, `NEW`, `OLD`, `MOD`, `SHR`, `SYSOUT`, `REUSE`, `LIKE`, `REFDD`, `SECMODEL`, `DSNTYPE`.
- Space: `SPACE`, `BLOCK`, `AVBLOCK`, `TRACKS`, `CYLINDERS`, `AVGREC`, `BLKSIZE`, `DIR`, `RELEASE`, `ROUND`, `CONTIG`, `MXIG`, `ALX`.
- Disposition: `KEEP`, `DELETE`, `CATALOG`, `UNCATALOG`.
- Volumes and units: `VOLUME` (including `VOLUME(REF=dsname)`), `UNIT`, `UCOUNT`, `PARALLEL`, `VSEQ`, `MAXVOL`, `PRIVATE`.
- SMS and classes: `STORCLAS`, `DATACLAS`, `MGMTCLAS`, `MAXGENS`, `EATTR`, `ROACCESS`, `GDGORDER`, `LGSTREAM`, `CCSID`, `BLKSZLIM`.
- DCB attributes: `RECFM`, `LRECL` (including `X` and `nnnnnK`), `BLKSIZE`, `DSORG`, `RECORG`, `KEYLEN`, `KEYOFF`, `BUFNO`, `BUFL`, `NCP`, `BFALN`, `BFTEK`, `EROPT`, `OPTCD`, `LIMCT`, `BUFOFF`, `DIAGNS`, `DEN`, `TRTCH`.
- Labels and tape: `LABEL`, `POSITION`, `ACCODE`, `PROTECT`, `EXPDT`, `RETPD`, `INPUT`, `OUTPUT`.
- SYSOUT options: `SYSOUT`, `DEST`, `HOLD`/`NOHOLD`, `COPIES`, `BURST`/`NOBURST`, `CHARS`, `FLASH`, `MODIFY`, `FCB`, `FORMS`, `OUTDES`, `UCS`, `WRITER`, `SPIN`, `SEGMENT`.
- z/OS UNIX paths: `PATH`, `PATHOPTS`, `PATHMODE`, `PATHDISP`, `FILEDATA`, `RLS`.
- Encryption and misc: `KEYLABL1`, `KEYLABL2`, `KEYENCD1`, `KEYENCD2`, `DSKEYLBL`, `FREEVOL`, `MAXGENS`, `TERM`.

Supported `FREE` keywords cover `FILE`/`DDNAME`, `DATASET`/`DSNAME`, `PATH`, `ALL`, `DEST`, `HOLD`/`NOHOLD`, `KEEP`/`DELETE`/`CATALOG`/`UNCATALOG`, `SYSOUT`, `SPIN`, and `PATHDISP`.

## TSO semantics

The parser applies the TSO/E default rules:

- `LIKE` or a space operand defaults the status to `NEW`.
- `COPIES` defaults the status to `SYSOUT` with the default class when no explicit status is given.
- `DATASET` or `DSNAME` without `LIKE` or a space operand defaults the status to `OLD`.
- A missing status with none of those operands is a parse error.
- A named `NEW` data set defaults to normal and conditional disposition `CATALOG`. An unnamed `NEW` data set becomes a temporary data set and defaults to `DELETE`. `OLD`, `MOD`, and `SHR` default to `KEEP`.
- When `FILE` is omitted or given as `FILE(*)`, the package assigns a DD name and returns it in `Result.DDName`.
- `REUSE` tries the allocation first. If allocation fails, it frees the named DD and retries once.
- A data set list on `DATASET`, such as `DA(a,b,c)`, becomes one allocation per name plus a verb 03 concatenation with DCCDDNAM.
- `FREE` with several targets issues one verb 02 request per target. `FREE ALL` enumerates current allocations with verb 07 information retrieval and deallocates dynamically allocated resources that are not marked in-use.
- `ALLOCATE` assigns the permanently allocated attribute with DALPERMA. After a successful allocation the package issues verb 02 with DUNREMOV to mark the resource not-in-use, matching TSO/E. `FREE` always includes DUNUNALC so it deallocates permanently allocated resources. Path allocations omit DALPERMA and skip the remove-in-use step because DALPATH restricts the accompanying keys.

## SVC 99 details

`Request` holds the verb code, flag fields, and a list of `TextUnit` values. `TextUnit` has a 16-bit key and one or more parameters. Each parameter is already encoded for SVC 99:

- Character parameters are EBCDIC. `EncodeEBCDIC` and `DecodeEBCDIC` use the IBM-1047 mapping for printable ASCII.
- Numeric parameters are big-endian. Some keys use EBCDIC text or digits, such as DALEXPDT, DALEXPDL, DALBSLM, and DALKYL1. DALRETPD uses binary bytes with a length of two or three. The package follows the IBM text unit description for each key.

The image builder places these structures in one below-the-bar block:

| Offset | Structure |
|---|---|
| 0 | S99RBP, a fullword with the high bit set and the 31-bit S99RB address in the low 31 bits |
| 4 | S99RB, 20 bytes, fullword aligned |
| next | S99RBX, 36 bytes, identifier `S99RBX` in EBCDIC and version 1 |
| next | S99TUPL, four bytes per text unit, high bit set on the last pointer |
| next | Text units, each four-byte aligned: key, parameter count, then length and parameter pairs |
| next | 72-byte OS save area used as R13 during SVC 99 |

The S99RBX extension has no message options enabled. It still supplies S99ERSN SMS reason codes and S99EERR/S99EINFO return-variable errors. Allocation requests always ask for DALRTDDN, DALRTDSN, DALRTVOL, and DALRTORG, so `Result` reports the assigned DD name, resolved data set name, first volume serial, and DSORG.

`Result` reports the SVC 99 return code from register 15, S99ERROR, S99INFO, S99ERSN, S99EERR, and S99EINFO. `DD` and `Command.Run` return a non-nil `*SVC99Error` when register 15 or S99ERROR is nonzero. A zero return code with an informational S99INFO value returns a successful result with `Info` set.

## Go assembly

`svc99_zos_s390x.s` saves the Go `g` register (R13), R14, and R15, loads R1 with the address of the S99RBP pointer word and R13 with the below-the-bar save area, executes `SYSCALL $99`, and restores the Go registers before returning R15. No addressing mode switch is required because SVC 99 permits callers in any AMODE when all parameter list addresses fit in 31 bits below 2 GB.

## Limitations

- `ALTFILE` and `USING` on `ALLOCATE` are TSO session concepts that have no direct SVC 99 text unit here; the parser rejects them with an error. TSO attribute lists cannot be read from a normal Go process.
- `ATTRLIST` and `OUTDES` on `FREE` are rejected because they are TSO session or SVC 109 dynamic output objects, not SVC 99 unallocation targets.
- `FREE ALL` skips allocations marked in-use. An allocation made by another program without removing the in-use attribute is not freed by `FREE ALL`, matching TSO/E behavior. TSO attribute lists are not SVC 99 resources, so `FREE ALL` does not touch them.
- The parser validates syntax and common ranges locally. Final validation of combinations and data set state belongs to dynamic allocation and appears in SVC 99 error and information codes.

## Testing

Run the platform independent tests on any platform:

```sh
go test ./...
```

On z/OS, the same command also runs the integration tests in `svc99_zos_test.go`. Those tests allocate and free DUMMY, temporary, named cataloged, concatenated, reused, and z/OS UNIX path resources, exercise `FREE` by DD name and data set name, and run `FREE ALL`. They clean up cataloged data sets afterwards.

## Files

| File | Purpose |
|---|---|
| `lexer.go`, `values.go` | TSO command scanner and value helpers |
| `alloc.go`, `alloc2.go` | ALLOCATE keyword table, handlers, defaults, and plan construction |
| `free.go` | FREE keyword table, handlers, and target requests |
| `keys.go` | SVC 99 verb, flag, text unit key, and parameter constants |
| `textunit.go`, `request.go` | Text unit encoders, request type, result type, and errors |
| `layout.go` | Below-the-bar SVC 99 image layout and result readback |
| `plan.go`, `exec.go` | Command type, orchestration, concat, REUSE, and FREE ALL |
| `ebcdic.go` | IBM-1047 EBCDIC conversion tables |
| `svc99_zos.go`, `svc99_zos_s390x.s` | z/OS `__malloc31` allocation and `SYSCALL $99` |
| `version.go`, `CHANGELOG.md` | Release version constant and release notes |

## Versioning

`go-dynalloc` follows Semantic Versioning. `dynalloc.Version` holds the version string, and each release has a Git tag `vX.Y.Z`.

## License

MIT. See `LICENSE`.
