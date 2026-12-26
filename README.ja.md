# browser-settings

[English](README.md) | 日本語

ブラウザに保存済みの設定を、選択した項目だけJSONで移すGo製CLIです。[MITライセンス](LICENSE) で公開しています。

## ダウンロード

[GitHub Releases](https://github.com/rako/browser-settings/releases/latest) から OS と CPU に合う ZIP を選んで展開します。Go のインストールは不要です。

| OS | Intel / AMD 64ビット | ARM 64ビット |
|---|---|---|
| Windows | windows-amd64 | windows-arm64 |
| macOS | darwin-amd64 | darwin-arm64（Apple Silicon） |
| Linux | linux-amd64 | linux-arm64 |

ZIP の SHA-256 をリリースの `SHA256SUMS` と照合できます。バイナリに配布者の電子署名はありません。macOS と Linux では下記の `.\browser-settings.exe` を `./browser-settings` に読み替えてください。

## サンプルで試す

個人の設定を含まない [サンプルJSON](examples/brave.example.json) で、縦タブ、ホームボタン、ダウンロード先の確認を有効にする場合の差分を確認できます。次のコマンドは設定を書き換えません。

```powershell
.\browser-settings.exe import brave examples/brave.example.json
```

## CLIの表示言語

既定は英語です。`ja_JP.UTF-8` や `ja-JP` などの日本語環境では日本語で表示します。`LC_ALL`、`LC_MESSAGES`、`LANGUAGE`、`LANG` の順に、最初に値が入っている環境変数を使います。いずれも未設定の場合、Windowsでは表示言語、macOSでは優先する言語の先頭を参照し、Linuxでは英語を使います。

`.\browser-settings.exe --help` で表示言語を確認できます。JSONの形式は共通です。OSやGoが返すエラーの詳細は別の言語で表示されることがあります。

## Windowsでの引っ越し

1. 移行元ブラウザを完全に終了します。PowerShellでexeのあるフォルダを開きます。
2. 次のコマンドで書き出します。既存のJSONは上書きしないため、更新時は別名にします。

```powershell
.\browser-settings.exe list brave
.\browser-settings.exe export brave brave.json
```

3. exeとJSONを新PCにコピーします。移行先ブラウザを一度起動し、対象プロファイルを作成してからバックグラウンドも含めて終了します。
4. 次の例では brave.json を使用します。1行目の差分を確認してから2行目で反映します。

```powershell
.\browser-settings.exe import brave brave.json
.\browser-settings.exe import brave brave.json --apply
```

別ブラウザへの移行は import の直後を chrome、edge、chromium、vivaldi、firefox に替えます。各ブラウザからの export も可能です。複数のプロファイルがある場合は list の結果からディレクトリを選びます。

```powershell
.\browser-settings.exe list chrome
.\browser-settings.exe import chrome brave.json --profile "$env:LOCALAPPDATA\Google\Chrome\User Data\Default"
```

標準配置以外でも --profile を使えます。Chromium系は Preferences、Firefoxは prefs.js のあるディレクトリを指定します。WindowsのブラウザにはWindows版を使ってください。WSLからはWindows側の起動を検出できません。

## 対象と制約

- Brave固有の縦タブ、新規タブの表示、Shieldsの表示、ツールバーなどを扱います。Shieldsのブロックルールは対象外です。
- Chromium系ではブックマークバー表示、フォントサイズなどを扱います。Firefoxとの間では言語、ダウンロード先の確認、スペルチェック、検索候補、Do Not Trackの対応する項目を変換します。Firefoxのスペルチェック値2は書き出しを省略します。
- 詳細は schema.go の fields にあります。保存ファイルに存在する対応項目だけを移し、他の項目は維持します。移行先で非対応のキーは「対象外」と表示します。既定値が省略された項目は移行先の設定をリセットしません。
- ブックマーク本体、履歴、Cookie、パスワード、拡張機能、検索エンジン、ログイン状態は移しません。Safariは未対応です。
- ブラウザのバージョン、同期、管理ポリシー、Firefoxの user.js によって設定が無視または上書きされる場合があります。起動後に画面でも確認してください。
- 変更時には同じディレクトリに元ファイル全体の .bak を作ります。戻すにはブラウザを終了し、表示された .bak を元の Preferences または prefs.js にコピーします。バックアップは個人情報を含む可能性があるため共有しないでください。

## GoとNix

ソース版ではGo 1.22以上を使います。外部Goモジュールへの依存はありません。

```sh
go test ./...
go vet ./...
go build -trimpath .
```

LinuxとmacOSではFlakesを有効にしたNixで次のように実行できます。ローカルのflake全体がNixストアにコピーされることがあるため、個人用JSONはソースの外に保管してください。

```sh
nix flake check
nix run . -- list brave
nix run . -- export brave "$HOME/brave.json"
nix run . -- import brave "$HOME/brave.json"
nix run . -- import brave "$HOME/brave.json" --apply
```

Home Managerではこのソースを配置して home.packages に (import ./browser-settings/default.nix { inherit pkgs; }) を追加できます。設定の適用はブラウザ終了後に手動で行います。
