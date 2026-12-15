# `ntopenwith` CHANGELOG

## v0.3.0 (2026-12-15)

* Update `golang.org/x/sys` to v0.51.0. Update the examples to Bubble Tea
  v2.3.0, ntfilepicker v0.2.2 and booba v0.14.0, and remove `wasm.work` and its
  Bubble Tea and clipboard forks so the browser demo builds with upstream
  modules alone. Run CI on Go 1.27.5.
* Deploy only the `ntwebterm/` runtime, not booba's legacy `ghostty-web/`
  alias, and link ntwebterm's license notices from the site footer.

## v0.2.0 (2026-11-27)

Web addresses: list the apps for a URL's scheme, save a choice, and open it
without a shell.

* Add `Target.URL`, with `Target.Normalize` and `Target.LaunchArgument`, for
  scheme-handler discovery, saved browser choices and shell-free Open on macOS,
  Windows and XDG desktops. A URL supports Open only. The lower-case scheme
  is the type and the default kind; set `Kind` (such as `"web"`) to share one
  default between schemes. Callers choose which schemes to expose.
* **Breaking:** a `ListApp` with no `Kinds` is offered for files only. List
  the scheme or the kind for an app that opens addresses.
* **Breaking:** a target that sets both `Path` and `URL` is an error. A target
  with neither, only `Ext` or `Kind`, lists apps and takes a default as
  before, and is refused when launched.
* Validate addresses: one that does not parse, or holds a space, a control
  character or a double quote (write it as `%22`), is refused, as is a
  one-letter scheme, which is a Windows drive path.
* `Resolver.AllApps` accepts representative URLs as well as file extensions,
  for settings screens.
* macOS: ask Launch Services about an address with every role, start the
  chosen handler by its bundle path, and pass `-u` to `open` so that a file of
  the same name in the working folder cannot shadow the address. Listings for
  addresses are cached by scheme.
* Linux and the BSDs: offer a scheme handler only when its entry declares
  `x-scheme-handler/<scheme>` and its `Exec` line has a whole `%u` or `%U`
  argument; the address is never appended to a line without one.
* Windows: read the URL `UserChoice` and `RegisteredApplications`, split a
  handler's registered command before putting the address in as one whole
  argument, and refuse a handler whose program is a relative path or a shell
  or script host (`cmd`, `powershell`, `conhost`, `wsl`, `msiexec` and the
  like).
* `ErrUnsupported` now reads "not supported"; the errors that wrap it say
  whether the platform or an Edit of a URL is the cause.
* Drop expired listings from the system cache when a new one is stored.
* Accept URLs in `ntopen list` and `ntopen open` (an existing file named like
  an address is still a file), and add a browser chooser to the pretend home
  in the native and WebAssembly demos.
* Add fuzz targets for `Exec` expansion, key files, URL validation, command
  substitution, editor settings, preferences and Windows URL commands, and
  `task fuzz` to run them.
* Update purego to v0.11.3 and `golang.org/x/sys` to v0.50.0. Update the
  examples to Bubble Tea v2.2.0 (and the js/wasm fork to match), Bubbles
  v2.2.2, Lip Gloss v2.1.1 and booba v0.13.0. Run CI on Go 1.27.4.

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
