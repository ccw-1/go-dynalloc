// Package dynalloc provides dynamic allocation for z/OS through SVC 99
// (DYNALLOC), with a parser for TSO/E style ALLOCATE and FREE commands.
//
// The package parses a command string such as
//
//	allocate da('CCW999.DUMPS') space(1200,50) cyl RECFM(F,B,S) lrecl(4160) blksize(4160) storclas(DUMPS) new
//
// into SVC 99 text units, places the S99RB, the S99RBX extension, the text
// unit pointer list, the text units, and an OS save area in one block of
// below-the-bar storage obtained from __malloc31, and issues SVC 99 through
// a small Go assembly wrapper (SYSCALL $99).
//
// DD parses and executes one command:
//
//	res, err := dynalloc.DD("free fi(MYDD) delete")
//
// Parse returns a Command without issuing the supervisor call, which is
// useful for inspecting generated text units or for running a command
// later with Command.Run.
//
// The z/OS implementation files carry the zos build tag. On other
// platforms the parser, text unit encoders, and SVC 99 image builder are
// still available and testable; Command.Run returns ErrUnsupported.
//
// All SVC 99 pointers are four-byte 31-bit addresses stored big-endian.
// Character text units and the S99RBX identifier are encoded in EBCDIC
// (IBM-1047 for plain ASCII input). Numeric text units use the encoding
// IBM documents for each key: big-endian binary unless a key specifies
// EBCDIC digits, such as DALEXPDT and DALEXPDL.
//
// The package keeps no mutable global allocation storage. Each request
// allocates its own below-the-bar block and releases it after the SVC 99
// call, so concurrent goroutines do not share parameter lists. MVS
// serializes dynamic allocation internally as needed.
package dynalloc
