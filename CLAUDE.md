# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What This Is

Go bindings for Discord's [libdave](https://github.com/discord/libdave) — the DAVE (Discord Audio/Video Encryption) protocol. Single `dave` package wrapping the C API via cgo.

## Build Commands

```bash
# Prerequisites: cmake, C++17 compiler, Go 1.22+
# First time: initialize submodules
git submodule update --init --recursive

# Build the C++ static library (build/libdave.a)
make

# Build Go package
CGO_ENABLED=1 go build ./dave/

# Vet
go vet ./dave/

# Clean C++ build artifacts
make clean
```

The Makefile runs cmake with vcpkg to build libdave from the git submodule at `libdave/`. vcpkg fetches OpenSSL 3.x and mlspp automatically.

## Architecture

All Go code lives in package `dave`. It wraps 41 C functions from `libdave/cpp/includes/dave/dave.h` using cgo.

### Handle Wrapper Pattern

Every C opaque handle gets a Go struct with:
- `Close() error` (idempotent, implements io.Closer)
- `runtime.SetFinalizer` as safety net (callers must still call Close)
- A `closed bool` field to prevent double-free

Handles: `Session`, `Encryptor`, `Decryptor`, `KeyRatchet`, `CommitResult`, `WelcomeResult`

**None are safe for concurrent use** — matches the C library contract.

### Callback Bridging via cgo.Handle

C callbacks invoke Go closures through this chain:

1. Go closure stored in `cgo.NewHandle()` → returns a `cgo.Handle` (uintptr)
2. Passed to C as `void* userData` via C helper `handleToPtr(uintptr_t)` (avoids go vet warning)
3. C calls the `//export`-ed trampoline in `callbacks_export.go`
4. Trampoline recovers closure: `cgo.Handle(uintptr(userData)).Value().(func(...))`

Exception: `SetLogSinkCallback` — the C API has no userData param, so uses a global `sync.Mutex`-protected variable in `callbacks.go`.

Each file that uses C callback function pointers declares its own `static` getter + `handleToPtr` in its cgo preamble (cgo preambles are file-scoped).

### cgo Platform Handling

`dave_cgo.go` sets linker flags:
- macOS: `-lc++`
- Other platforms: `-lstdc++`

### Memory Patterns

- **C-allocated output buffers** (authenticator, key package, roster IDs, signatures): copied to Go via `C.GoBytes`, then freed with `C.daveFree`
- **Go→C string args**: `C.CString` + `defer C.free`
- **Go→C byte slices**: pass `&slice[0]` directly (no copy), guard `len == 0` with nil
- **Roster member IDs are `uint64`**, not strings — converted via `unsafe.Slice`
- **KeyRatchet ownership**: the C API does NOT take ownership when passed to Encryptor/Decryptor; caller manages lifetime of all handles independently
