# Rust Development Standard

Standard for Rust command-line tools, libraries and services. Apply it whenever Rust code, `Cargo.toml`, tests, lint configuration or release builds are written or reviewed. Complements: `TAURI.md` (Tauri v2 apps). The project's existing conventions (error crates, async runtime, workspace layout) apply first; this file fills the gaps.

Last verified: 2026-12-16

---

## Toolchain & `Cargo.toml`

- Use **the current stable** Rust; check with `rustc --version` and the release notes at <https://blog.rust-lang.org/releases/>. Never assume a version number from memory.
- New crates use **`edition = "2024"`** (what `cargo new` writes). Never downgrade the edition of an existing crate; migrating to a newer edition (`cargo fix --edition`) is a dedicated change.
- `rust-version` is the **minimum** Rust version the crate needs (MSRV). Raise it only when the code uses a newer feature, and treat raising it as a minor-version change for a published library.
- When the project pins the toolchain in `rust-toolchain.toml` (`channel`, `components = ["rustfmt", "clippy"]`, `targets`), use that version; pin it there rather than in scripts so lint results do not change between machines.
- Lint levels live in the `[lints]` table of `Cargo.toml` (in a workspace: `[workspace.lints]` plus `[lints] workspace = true` in each member — they are not inherited otherwise):

```toml
[lints.rust]
unsafe_code = "forbid"          # remove only for a crate that needs unsafe, with the user's approval
missing_debug_implementations = "warn"

[lints.clippy]
undocumented_unsafe_blocks = "warn"
```

- Commit `Cargo.lock`, for binaries and libraries alike (`cargo new` tracks it by default); it does not affect a library's users. A library that wants to test the newest compatible dependencies adds a CI job that runs `cargo update` first. Never commit `[patch]` entries or `path =` dependencies that point outside the repository.

---

## Project Layout

```text
<crate>/
├── Cargo.toml
├── Cargo.lock
├── src/
│   ├── main.rs        # binary: argument parsing, wiring, exit code
│   ├── lib.rs         # library root: the testable code, public API
│   └── <module>.rs    # a module with submodules: <module>.rs + <module>/ (no mod.rs)
├── tests/             # integration tests: one crate per file, public API only
├── benches/           # benchmarks, when the project has them
└── examples/          # runnable examples (`cargo run --example <name>`)
```

- A binary keeps `main.rs` thin and puts its logic in `lib.rs` (same package), so integration tests and other crates can use it.
- Several crates share one `[workspace]` at the root, with `members`, `[workspace.package]` (edition, rust-version, license) and `[workspace.dependencies]` for shared versions.
- Modules and files are `snake_case`; types and traits `UpperCamelCase`; functions, methods and variables `snake_case`; constants and statics `SCREAMING_SNAKE_CASE` (Rust API Guidelines, C-CASE).
- Keep items private by default; `pub(crate)` before `pub`. Every `pub` item of a library is part of its API.

### Entry point

```rust
use std::process::ExitCode;

fn main() -> ExitCode {
    match mytool::run(std::env::args_os().skip(1)) {
        Ok(()) => ExitCode::SUCCESS,
        Err(err) => {
            eprintln!("error: {err:#}");
            ExitCode::FAILURE
        }
    }
}
```

Only `main` decides the exit code or calls `std::process::exit`; every other function returns a `Result`.

---

## Error Handling

- Recoverable failures return `Result<T, E>`; `panic!` is for bugs (broken invariants), never for input, I/O or network failures.
- **Libraries** define their own error types: an `enum` per domain implementing `std::error::Error` + `Display` + `Debug` (`thiserror` derives them; it is a third-party crate — use it when the project already does or the user agrees). Error types are `Send + Sync + 'static` and keep the cause in `source()`.
- **Binaries** may use one dynamic error type at the top (`Box<dyn std::error::Error + Send + Sync>`, or `anyhow` when the project uses it) and add context where the error is propagated.
- Propagate with `?`; add context that says what was being done (`"read config {path}"`), not just the low-level cause.
- Error messages are lowercase, without trailing punctuation (`"invalid port: {value}"`).
- No `unwrap()`/`expect()` on values that come from input, files, the network or the environment. `expect("reason")` is acceptable only for invariants the code guarantees, with a message stating that invariant. Tests may unwrap.
- Avoid indexing and arithmetic that can panic on untrusted values: use `.get()`, `checked_*`/`saturating_*`, and `TryFrom` instead of `as` for narrowing conversions.

---

## Ownership, Types & APIs

- Accept borrowed, general types in arguments (`&str`, `&[T]`, `&Path`, `impl AsRef<Path>`, `impl IntoIterator`); return owned types. Clone only where ownership is really needed.
- Conversion names follow the API Guidelines: `as_` (cheap borrow), `to_` (expensive or owned copy), `into_` (consumes `self`); getters have no `get_` prefix.
- Derive the common traits a type can support (`Debug`, `Clone`, `PartialEq`, `Eq`, `Hash`, `Default`) — `Debug` on every public type.
- Make invalid states unrepresentable: `enum`s instead of flag combinations, newtypes for validated values (`struct Port(u16)` built through `TryFrom`), `#[non_exhaustive]` on public enums and structs that may grow.
- Prefer iterators and `match` with exhaustive arms; avoid `_ =>` on enums you own, so a new variant is a compile error where it must be handled.
- No global mutable state; pass configuration and handles explicitly. `static` with `LazyLock`/`OnceLock` only for true process-wide constants.

---

## `unsafe`

- New code needs no `unsafe`. Keep `unsafe_code = "forbid"` unless the crate wraps FFI or a proven hot path, and ask the user before removing it.
- Every `unsafe` block has a `// SAFETY:` comment stating which invariants make it sound; every `unsafe fn` documents its contract in a `# Safety` doc section.
- Edition 2024 requires `unsafe` blocks inside `unsafe fn` bodies (`unsafe_op_in_unsafe_fn`) and `unsafe extern` blocks; keep each `unsafe` block as small as possible.
- Wrap `unsafe` in a small safe abstraction with tests (and Miri, `cargo +nightly miri test`, when the project uses it).

---

## Concurrency & Async

- Threads: prefer scoped threads (`std::thread::scope`) and channels over shared mutable state; `Arc<Mutex<T>>` only for shared state that really needs it. Never hold a `std::sync::Mutex` guard across an `.await`.
- Async: use the runtime the project already has (usually Tokio). Blocking work (file hashing, heavy CPU, synchronous I/O) goes to `spawn_blocking` or a thread pool, never directly in an async task.
- Every spawned task or thread has an owner that waits for it (`JoinHandle`, `JoinSet`, scoped threads) and a way to stop it (cancellation token, closed channel).
- Put timeouts on network calls; propagate cancellation instead of detaching work.

---

## Logging & Output

- Use the project's logging facade (`log` or `tracing`); a library only emits through the facade and never installs a subscriber/logger.
- Logs and diagnostics go to **stderr**; stdout is the program's output (CLI results, or the protocol stream of a stdio server). No `println!` debugging left in code; no `dbg!` in commits (`clippy::dbg_macro`).
- Never log secrets, tokens or full environment dumps.

---

## Running External Commands & Files

- `std::process::Command` with each argument as a separate `.arg()`; never build a string for `sh -c` from variables. Put `--` before user-supplied operands when the tool supports it.
- Check `status.success()` and include the command name and trimmed stderr in the error.
- Privileged commands (`sudo`, `pkexec`) use absolute paths, never a `PATH` lookup.
- Build paths with `Path::join`; treat paths from users or config as untrusted: canonicalize and check they stay inside the allowed base directory.
- Write files atomically (temporary file in the same directory + `sync_all` + rename); files holding secrets are created with mode `0o600` (`std::os::unix::fs::OpenOptionsExt::mode`).

---

## Documentation

- Every public item has a `///` doc comment; the crate root has a `//!` overview with an example (`C-CRATE-DOC`).
- Document failure modes in `# Errors`, `# Panics` and `# Safety` sections where they apply.
- Examples in docs compile and run as doc tests; they use `?`, not `unwrap()` (wrap them in a function returning `Result` when needed).
- `cargo doc --no-deps` builds without warnings.

---

## Testing

| Kind | Where | Use for |
|---|---|---|
| Unit | `#[cfg(test)] mod tests` in the same file | Private functions, invariants, edge cases |
| Integration | `tests/*.rs` | The public API as a user sees it |
| Doc tests | `///` examples | Examples that must keep compiling |
| Property / fuzz | `proptest`, `cargo fuzz` — when the project has them | Parsers and anything taking untrusted input |

- Test names describe behavior (`rejects_port_above_65535`). Use `assert_eq!`/`assert!` with a message when the values alone are not explanatory.
- No network, no real system changes, no dependence on installed tools: inject traits or fakes; use temporary directories (`tempfile`, or `std::env::temp_dir()` with a unique name) and never the real home directory or user config.
- Tests that change process-wide state (environment variables, the current directory) are serialized or avoided; environment mutation is `unsafe` in edition 2024.
- Every bug fix gets a regression test that fails without the fix.

---

## Dependencies & Security

- Prefer the standard library. Each new dependency needs a reason: maintained, widely used, small transitive tree, compatible license. Disable default features you do not need (`default-features = false`).
- Version requirements are caret ranges (`serde = "1.0.219"`); update deliberately (`cargo update -p <crate>`), one logical upgrade per change, with tests run.
- Audit with `cargo audit` (RustSec advisory database), or `cargo deny check` when the project has a `deny.toml` (licenses, sources and bans as well). Upgrade the affected crate; ignoring an advisory needs a written reason and the user's approval.
- Review new `build.rs` scripts and proc-macro crates with extra care: they run code at build time.

---

## Libraries: Versioning & Publishing

- Follow SemVer as Cargo defines it (<https://doc.rust-lang.org/cargo/reference/semver.html>): removing or renaming a public item, adding a required trait method, or adding a field to an exhaustive public struct is a major change.
- Fill `description`, `license`, `repository`, `readme`, `keywords`, `categories` and `rust-version` in `Cargo.toml`; check the package with `cargo package --list` and `cargo publish --dry-run` before publishing.
- `cargo-semver-checks` (third-party) catches accidental breaking changes; run it before a release when the project uses it.

---

## Release Builds

```toml
[profile.release]
strip = true          # drop symbols from the binary
lto = "thin"          # or "fat" for the smallest/fastest binary, slower builds
codegen-units = 1     # better optimization, slower builds
# panic = "abort"     # only when nothing relies on unwinding (catch_unwind, panicking tests in release)
```

- Build with `cargo build --release --locked` so the build uses exactly `Cargo.lock`.
- Cross-compile with installed targets (`rustup target add <triple>`) and the matching linker; static Linux binaries use the `x86_64-unknown-linux-musl` target.
- Name artifacts `<name>-<version>-<target-triple>` and publish a SHA-256 `checksums.txt` alongside them.
- Embed the version from `CARGO_PKG_VERSION` (`env!("CARGO_PKG_VERSION")`); never hard-code it twice.

---

## CI

Run the [Quality](#quality) commands on every push and pull request, with the toolchain pinned (`rust-toolchain.toml`) and the Cargo cache enabled. Test the declared MSRV in a separate job when the crate sets `rust-version`. Use least-privilege workflow permissions and pin third-party actions by commit SHA.

---

## Anti-Patterns

| Anti-pattern | Why | Instead |
|---|---|---|
| `unwrap()`/`expect()` on input or I/O | Panics on bad input, aborts with `panic = "abort"` | `?` with a meaningful error |
| `Result<T, String>` in a library API | Callers cannot match on causes | An error `enum` implementing `Error` |
| `#[allow(...)]` to silence a lint | Hides real problems | Fix the code; a justified `#[expect(lint, reason = "...")]` with the user's approval |
| `as` for narrowing numeric conversions | Silent truncation | `TryFrom` / `try_into()` |
| `unsafe` without a `SAFETY:` comment | Unreviewable soundness | Smallest block + documented invariants |
| Blocking I/O inside an async task | Stalls the runtime | `spawn_blocking` or async I/O |
| Holding a `Mutex` guard across `.await` | Deadlocks, `!Send` futures | Scope the guard, or an async-aware mutex |
| `Command::new("sh").arg("-c").arg(format!(...))` | Shell injection | `Command::new(tool).arg("--").arg(value)` |
| `.clone()` to satisfy the borrow checker everywhere | Hidden cost, unclear ownership | Borrow, restructure, or take ownership on purpose |
| Tests reading the real home directory | Destroys user data, flaky | Temporary directories, injected paths |

---

## Quality

Run before reporting any Rust change as done (CI runs the same list):

```bash
cargo fmt --all -- --check
cargo clippy --workspace --all-targets --all-features -- -D warnings
cargo test --workspace --all-features
cargo doc --workspace --no-deps          # libraries: no warnings
cargo audit                              # or: cargo deny check, when deny.toml exists
cargo build --release --locked           # when the change touches build or release settings
```

When a command could not run (e.g. `cargo audit` is not installed), say so in the report instead of skipping it silently.
