# `ntopenwith` CHANGELOG

## Unreleased

* Add `Target.URL` (with `Target.Normalize` and `Target.LaunchArgument`) for
  scheme-handler discovery, saved browser choices and shell-free Open on macOS,
  Windows and XDG desktops. The scheme supplies the default kind. Callers
  choose which schemes to expose. On macOS, URL launches pass `-u` to `open` so
  a matching relative file path cannot shadow the address.
* A target may not set both `Path` and `URL`. A target with neither, only
  `Ext` or `Kind`, still lists apps and takes a default as in v0.1.2, and is
  refused when launched. `Resolver.AllApps` accepts file extensions and
  representative URLs for settings screens.
* Refuse a URL holding a double quote, which a valid URL writes as `%22`.
* On macOS, start a chosen URL handler by its bundle path, as for files, so
  the copy listed is the copy started.
* Offer a `ListApp` for a URL only when its `Kinds` lists the scheme or kind;
  an app with no `Kinds` stays for files. Refuse a URL whose scheme is one
  letter, which is a Windows drive path.
* Offer an XDG scheme handler only when its `Exec` line has a whole `%u` or
  `%U` argument; the address is never appended to a line without one.
* Refuse Windows URL handlers whose program is a relative path or one of the
  shells and script hosts (`conhost`, `wt`, `wsl`, `bash`, `sh`, `msiexec`,
  `regsvr32`, `forfiles`, `powershell_ise`).
* Share the macOS listing cache for addresses by scheme, and drop expired
  listings from the cache on every OS.
* Add fuzz targets for `Exec` expansion, key files, URL validation, command
  substitution, editor settings, preferences and Windows URL commands, and
  `task fuzz` to run them.
* Update purego to v0.11.3 and `golang.org/x/sys` to v0.50.0; update the
  examples to Bubble Tea v2.2.0 (and the js/wasm fork to match), Bubbles v2.2.2, Lip Gloss v2.1.1 and booba
  v0.13.0; run CI on Go 1.27.4.
* `List`'s `Launch` reports `ErrNotOffered` for an app it does not offer
  before it checks the path, as it did in v0.1.2.
* Accept URLs in `ntopen list` and `ntopen open` (an existing file named like
  an address is still a file), and add a browser chooser
  to the pretend home in the native and WebAssembly demos.

## v0.1.2 (2026-11-04)

* Update the examples to ntfilepicker v0.2.1 and booba v0.12.1 at
  `nimbleterminal.dev/booba`, including its ntwebterm browser assets.

## v0.1.1 (2026-10-20)

* Find Windows handler names through ApplicationName and executable descriptions
  or base names when the shell has no friendly name, including packaged apps.
* Match `HideFor` and `ListApp.Kinds` kinds and extensions without regard to case.
* Resolve Linux/BSD MIME aliases and offer parent-type handlers and defaults,
  including `text/plain` editors for source files.
* Clarify Windows console-close behavior for GUI child launches in the README.
* Build as well as vet js/wasm in the cross-platform checks to catch link failures.

## v0.1.0 (2026-10-20)

First release.

* Add `Target`, `Verb` (`Open`, `Edit`), `App` and `Source`: which apps can open
  or edit a file, and how to launch one without a shell.
* Add `system.System()`: the operating system's own handlers and defaults, with
  Edit as a verb of its own. macOS through Launch Services (no CGO), Linux and
  the BSDs through the XDG files, Windows through the registry and the shell;
  empty on other platforms and under `js/wasm`. `system.Refresh()` drops the
  five-second listings.
* Add `List`, `ListApp`, `TerminalEditor` and `TerminalEditors`: a program's own
  apps, and the editor named by `$VISUAL` or `$EDITOR` (for text only).
* Add `Layered` with `Hide`, `HideFor`, `Rename`, `Rank`, `Alias` and
  `Override`: one source corrected by another, with old app IDs kept as
  aliases.
* Add `Preferences` (IDs only) with a bounded file format, and
  `LoadLegacyPreferences` for gloss's earlier one.
* Add `Resolver`: the saved choice, then the OS default, for Open and Edit;
  `ErrChoose` when Edit has no default, `ErrNoEditor` when nothing can edit the
  file; `Choices`, `AllApps`, `SetDefault`, `SetHidden`.
* Add `Reveal`, `Command` and `Start`.
* Add `examples/ntopen`, a command that lists, opens and edits with the above.
* Add `examples/choose`, a Bubble Tea host on ntfilepicker that opens and edits
  files and shows the "Open with" and "Edit with" choosers, with a `-pretend`
  mode over a made-up home folder. The examples are now a module of their own.
* Add a browser demo of `examples/choose`, at
  <https://nimbleterminal.github.io/ntopenwith/>.

Known limits: Windows is tested by CI only, not yet on a desktop. Where
Windows has no friendly name for a handler (Notepad as a packaged app), the
handler is shown by its ProgID, such as `txtfile`.
