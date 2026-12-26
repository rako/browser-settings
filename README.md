# browser-settings

English | [日本語](README.ja.md)

Move selected browser preferences to a new computer or a different browser using a JSON file. This [MIT-licensed](LICENSE) Go CLI supports Brave, Chrome, Edge, Chromium, Vivaldi, and Firefox. It previews changes before writing them and backs up the original settings file.

## Download

Download and extract the ZIP for your operating system and processor from [GitHub Releases](https://github.com/rako/browser-settings/releases/latest). The binaries run without a Go installation.

| OS | Intel / AMD 64-bit | ARM 64-bit |
|---|---|---|
| Windows | windows-amd64 | windows-arm64 |
| macOS | darwin-amd64 | darwin-arm64 (Apple Silicon) |
| Linux | linux-amd64 | linux-arm64 |

You can compare the ZIP's SHA-256 hash with the release's `SHA256SUMS` file. The binaries have no publisher signature.

## Preview the sample

Open PowerShell in the extracted folder. On macOS or Linux, open a terminal and replace `.\browser-settings.exe` with `./browser-settings` in the examples.

The [sample JSON](examples/brave.example.json) enables vertical tabs, the Home button, and a prompt for the download location. This command shows what would change without writing to your profile.

```powershell
.\browser-settings.exe import brave examples/brave.example.json
```

## CLI language

The CLI defaults to English and switches to Japanese for locales such as `ja_JP.UTF-8` or `ja-JP`. It uses the first nonempty variable in this order — `LC_ALL`, `LC_MESSAGES`, `LANGUAGE`, then `LANG`. If none is set, it checks the Windows display language or the first preferred language on macOS. On Linux it falls back to English.

Run `./browser-settings --help` to check the language. The JSON format stays the same. System and Go error details may appear in a different language.

## Move settings to a new computer

### 1. Export on the old computer

Quit the browser completely, including background processes. List your profiles and export your settings. Choose a new filename for each export because the tool refuses to overwrite existing files.

```powershell
.\browser-settings.exe list brave
.\browser-settings.exe export brave brave.json
```

### 2. Preview and apply on the new computer

Copy `brave.json` to the new computer and get the binary for that system. Launch the destination browser once to create a profile, then quit it completely. Review the first command's output before running the second.

```powershell
.\browser-settings.exe import brave brave.json
.\browser-settings.exe import brave brave.json --apply
```

### Choose a different browser or profile

Use `brave`, `chrome`, `edge`, `chromium`, `vivaldi`, or `firefox` with any command. For example, to preview Brave settings in Chrome on Windows, run

```powershell
.\browser-settings.exe list chrome
.\browser-settings.exe import chrome brave.json --profile "$env:LOCALAPPDATA\Google\Chrome\User Data\Default"
```

If you have multiple profiles, select a directory from the `list` output with `--profile`. For custom locations, specify the directory containing `Preferences` for Chromium-based browsers or `prefs.js` for Firefox. Use the Windows binary for Windows browsers. WSL cannot detect whether they are running.

## What transfers

- **Brave** supports vertical tabs, new tab page options, Shields display preferences, and toolbar settings. Shields blocking rules stay on the original computer.
- **Chromium-based browsers** share options such as bookmark bar visibility and font sizes.
- **Firefox** can exchange language preferences, download prompts, spell checking, search suggestions, and Do Not Track settings with Chromium-based browsers. Export skips Firefox spell-check mode 2.

The `fields` table in `schema.go` lists the supported keys. Only settings explicitly saved in the source profile transfer. Missing defaults and unsupported settings leave the destination unchanged.

Bookmarks, history, cookies, passwords, extensions, search engines, and signed-in sessions are excluded. Safari is unsupported. Browser versions, sync, managed policies, or Firefox's `user.js` may override settings. Check them after restarting the browser.

## Undo an import

Before writing changes, the tool saves the original file in the same directory and prints the backup path. Quit the browser and copy that `.bak` file over the original `Preferences` or `prefs.js` file. Keep backups private because they contain the entire preferences file.

## Build with Go

Use Go 1.22 or later. The project has no external Go module dependencies.

```sh
go test ./...
go vet ./...
go build -trimpath .
```

## Run with Nix

On Linux and macOS, enable flakes and run these commands from the source directory. Keep personal JSON files outside that directory because Nix may copy the entire flake into the Nix store.

```sh
nix flake check
nix run . -- list brave
nix run . -- export brave "$HOME/brave.json"
nix run . -- import brave "$HOME/brave.json"
nix run . -- import brave "$HOME/brave.json" --apply
```

For Home Manager, place the source in `./browser-settings` relative to your configuration and add `(import ./browser-settings/default.nix { inherit pkgs; })` to `home.packages`. Apply settings manually after closing the browser.
