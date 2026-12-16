# Dart Development Standard

Standard for Dart command-line tools, packages and servers. Apply it whenever Dart code, `pubspec.yaml`, tests, analysis options or compiled releases are written or reviewed. Complements: `FLUTTER.md` (Flutter apps). The project's existing conventions apply first; this file fills the gaps.

Last verified: 2026-12-16

---

## SDK & `pubspec.yaml`

- Use **the current stable** Dart SDK; check with `dart --version` and the changelog at <https://dart.dev/changelog>. Never assume a version number from memory.
- `environment: sdk:` is the **minimum** SDK the code needs (`sdk: ^3.x.0`); it also sets the **language version** of the package, which decides the features and the formatter style available. Raise it only when the code uses a newer feature or API.
- Before using a recent language feature, check the version that introduced it at <https://dart.dev/resources/language/evolution> against the package's lower SDK bound (e.g. records and patterns 3.0, digit separators 3.6, null-aware elements 3.8, dot shorthands 3.10, primary constructors 3.13).
- Dependencies use caret constraints (`^1.4.0`); dev-only tools go in `dev_dependencies`. Never commit `dependency_overrides` or `path:` dependencies that point outside the repository.
- **`pubspec.lock`:** commit it for applications (CLI tools, servers); do not commit it for reusable packages.
- Several packages in one repository use a pub workspace (`workspace:` in the root `pubspec.yaml`, `resolution: workspace` in each member).

---

## Project Layout

```text
<package>/
├── pubspec.yaml
├── analysis_options.yaml
├── CHANGELOG.md
├── bin/<name>.dart        # CLI entry points: argument parsing, wiring, exit code
├── lib/
│   ├── <package>.dart     # public API: exports from src/
│   └── src/               # implementation, private to the package
├── test/                  # *_test.dart, mirrors lib/src
├── example/               # usage example (packages)
└── tool/                  # development scripts
```

- Other packages import only `package:<name>/<name>.dart` (or other files directly under `lib/`); nothing imports another package's `lib/src/`.
- Inside the package, use `package:` imports for files under `lib/`; relative imports only between files under the same top-level folder.
- Files, folders, packages and import prefixes are `lowercase_with_underscores`; types, extensions and enums `UpperCamelCase`; everything else, constants included, `lowerCamelCase` (Effective Dart).

### Entry point

```dart
import 'dart:io';

import 'package:mytool/mytool.dart';

Future<void> main(List<String> args) async {
  try {
    await run(args, stdout: stdout);
  } on UsageException catch (e) {
    stderr.writeln(e);
    exitCode = 64; // usage error
  } on ToolException catch (e) {
    stderr.writeln('error: ${e.message}');
    exitCode = 1;
  }
}
```

- Set `exitCode` and return instead of calling `exit()`, so pending output is flushed and `finally` blocks run; `exit()` only when the process must stop immediately.
- Parse arguments with `package:args` (`ArgParser`, `CommandRunner`) rather than by hand.
- Results go to `stdout`; errors, progress and diagnostics to `stderr`.

---

## Language Rules

- **Null safety:** no `!` unless the invariant is local and obvious; prefer flow analysis, `?.`, `??`, `if (x case final v?)` and early returns. `late` only when initialization is guaranteed before use.
- **Types:** annotate public API types and every function's return type; no `dynamic` except at untyped boundaries (decoded JSON), converted to typed models immediately. No `Object?` casts scattered through code.
- **Immutability:** `final` locals and fields by default; `const` constructors for value types; immutable models with `copyWith`. Expose collections as unmodifiable views (`List.unmodifiable`, `UnmodifiableListView`).
- **Modeling:** `sealed` classes with exhaustive `switch` for states and results; records for small multi-value returns; patterns to destructure JSON and records; extension types to give a validated value its own type at no runtime cost.
- **Class modifiers** in public APIs: `final` or `base` for classes not meant to be implemented or extended outside the package, `interface` for contracts — changing them later is a breaking change.
- Prefer `switch` expressions over `if`/`else` chains on the same value; no `default`/`_` on sealed types or enums you own, so a new case is a compile error where it must be handled.
- Use newer syntax (primary constructors, dot shorthands) only when the package's SDK lower bound allows it and the codebase already does; do not mix styles inside a file.

---

## Error Handling

- Throw `Exception` subtypes for recoverable failures (`class ConfigException implements Exception`); `Error` subtypes (`ArgumentError`, `StateError`) only for programming errors, which callers must not catch.
- Catch specific types (`on FileSystemException catch (e)`); never an empty `catch`, never `catch (e)` that swallows everything except at the top level, where it is reported.
- Use `rethrow` to propagate unchanged; wrap with context when crossing a layer, keeping the original error and stack trace (`Error.throwWithStackTrace` when rethrowing a different error).
- Messages are readable for the user; stack traces, URLs with tokens and server internals go to logs.
- Never log secrets or personal data. Use `package:logging` (or the project's logger) instead of `print` (`avoid_print` lint).

---

## Async, Streams & Isolates

- Every `Future` is awaited or explicitly handed off with `unawaited(...)` (enable `unawaited_futures`); never mix `.then()` chains and `await` in one function.
- Cancel `StreamSubscription`s and `Timer`s you create, and close `StreamController`s and `HttpClient`s you own (`finally` or a `dispose`/`close` method).
- Put timeouts on network calls (`.timeout(...)`, client timeouts).
- CPU-heavy work runs off the main isolate with `Isolate.run`; long-lived workers use `Isolate.spawn` with ports. Isolates share no memory: send plain data.
- Synchronous `dart:io` APIs (`readAsStringSync`, `Process.runSync`) only in CLI code where blocking is acceptable, never in servers or request paths.

---

## Processes & Files

- `Process.run`/`Process.start` with the executable and a **list** of arguments; never `runInShell: true` or `bash -c` with interpolated values. Put `--` before user-supplied operands when the tool supports it.
- Check `exitCode`; include the command name and trimmed stderr in the thrown exception. Drain or forward `stdout`/`stderr` of started processes, or they can block.
- Privileged commands (`sudo`, `pkexec`) use absolute paths, never a `PATH` lookup.
- Build paths with `package:path` (`p.join`, `p.normalize`); treat paths from users or config as untrusted: resolve them (`File.resolveSymbolicLinks`) and check they stay inside the allowed base directory.
- Write files atomically (temporary file in the same directory, then `rename`); files holding secrets get mode `0600`.

---

## Documentation

- Every public API member has a `///` doc comment starting with a one-sentence summary; reference other members in brackets (`[parse]`).
- Packages ship a `README.md`, a `CHANGELOG.md` with one section per released version, and an `example/`.
- `dart doc` builds without warnings for a published package.

---

## Testing

| Kind | Package / API | Use for |
|---|---|---|
| Unit | `package:test` (`test`, `group`, `expect`) | Functions, models, business rules |
| CLI | `package:test` + `Process.run` on `bin/` | Exit codes and output of the compiled or `dart run` tool |
| Coverage | `dart test --coverage=coverage` + `package:coverage` | Finding untested code |

- Tests live under `test/` with names ending in `_test.dart`; descriptions read as behavior (`'rejects a port above 65535'`).
- Mock at the service boundary with **mocktail** or **mockito** (whichever the project uses), or hand-written fakes.
- No real network, no files outside temporary directories (`Directory.systemTemp.createTemp`, removed in `tearDown`), no real home directory or user config.
- Use `package:fake_async` (or `package:clock`) for timers and dates instead of real delays.
- Every bug fix gets a regression test that fails without the fix.

---

## Analysis & Formatting

- `analysis_options.yaml` includes `package:lints/recommended.yaml` (pure Dart; `flutter_lints` is for Flutter code) and enables stricter checks:

```yaml
include: package:lints/recommended.yaml

analyzer:
  language:
    strict-casts: true
    strict-inference: true
    strict-raw-types: true

linter:
  rules:
    - unawaited_futures
    - avoid_dynamic_calls
    - prefer_final_locals
```

- Do not disable a rule without the user's approval; prefer a targeted `// ignore: rule_name` with a reason.
- `dart format` output is mandatory; never hand-format. The style follows the package's language version.
- Apply mechanical fixes with `dart fix --dry-run`, then `dart fix --apply`, and review the diff.

---

## Dependencies & Publishing

- Each new package needs a reason: maintained, good pub.dev score, verified publisher when possible, compatible license, small transitive tree.
- Check with `dart pub outdated`; upgrade deliberately (`dart pub upgrade <pkg>`, `--major-versions` only on purpose), one logical upgrade per change, with tests run.
- Generated code (`build_runner`): follow the project's policy on committing generated files; regenerate with `dart run build_runner build --delete-conflicting-outputs`.
- Publishing: follow SemVer (a breaking change bumps the major version, or the minor below 1.0.0), update `CHANGELOG.md` and `version:`, then `dart pub publish --dry-run` before `dart pub publish`. Prefer automated publishing from CI with a tag once the package exists.

---

## Compiling & Releases

- Ship CLI tools as native executables: `dart compile exe bin/<name>.dart -o build/<name>` (a package with build hooks uses `dart build cli`). `exe` output cannot use `dart:mirrors`.
- Cross-compilation from the SDK targets Linux only (`--target-os linux --target-arch arm64|x64|...`); build macOS and Windows executables on those systems.
- Embed the version at compile time (`-Dversion=1.2.3`, read with `String.fromEnvironment('version')`) or from a generated file; never keep it in two places.
- Name artifacts `<name>-<version>-<os>-<arch>` and publish a SHA-256 `checksums.txt` alongside them.

---

## CI

Run the [Quality](#quality) commands on every push and pull request with the SDK version pinned, `dart pub get` first, and the pub cache enabled. Use least-privilege workflow permissions and pin third-party actions by commit SHA.

---

## Anti-Patterns

| Anti-pattern | Why | Instead |
|---|---|---|
| `dynamic` and unchecked casts from JSON | Runtime errors far from the cause | Typed models, patterns, `strict-casts` |
| `!` to silence the analyzer | Null errors at runtime | Flow analysis, `??`, early return |
| Unawaited `Future` without `unawaited()` | Lost errors, races | `await`, or `unawaited(...)` on purpose |
| Empty `catch` / catching `Error` | Hides bugs | Specific `on` clauses, rethrow |
| `exit()` in library code | Skips cleanup, untestable | Throw; set `exitCode` in `bin/` |
| `Process.run('sh', ['-c', '... $value'])` | Shell injection | Executable + argument list |
| Importing another package's `lib/src/` | Breaks on any internal change | Its public library files |
| `print` for logs | Pollutes stdout, no levels | `package:logging`, stderr |
| Committing `pubspec.lock` in a reusable package | Hides version conflicts users will hit | Commit it only for applications |
| Real network or home directory in tests | Flaky, destroys user data | Fakes and temporary directories |

---

## Quality

Run before reporting any Dart change as done (CI runs the same list):

```bash
dart pub get
dart format --output=none --set-exit-if-changed .
dart analyze --fatal-infos
dart test
dart pub publish --dry-run    # packages meant for pub.dev
dart compile exe bin/<name>.dart -o build/<name>   # when the change touches a shipped CLI
```

When a command could not run, say so in the report instead of skipping it silently.
