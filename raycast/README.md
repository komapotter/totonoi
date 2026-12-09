# totonoi Raycast 拡張

選択中のテキスト（なければクリップボード）を `totonoi` CLI に渡し、フィラーを除いたプロンプトで置き換えます。

## 開発モードでの導入

リポジトリをクローンした状態で:

```sh
cd raycast
npm install
npm run dev
```

`npm run dev` は Raycast に開発用拡張として読み込みます。Raycast が起動している必要があります。

ホットキーは Raycast の設定（Extensions → totonoi → プロンプトに整える）から割り当ててください。

## コマンド

- **プロンプトに整える**: 選択中のテキストを整形し、`Clipboard.paste` でその場に置き換える。失敗時はトースト。
- **プロンプトに整える（入力）**: テキストエリアに入力（音声入力可）し、送信で整形して前面アプリに貼り付ける。

## 設定

- **totonoi のパス**: 既定は Apple Silicon Homebrew の `/opt/homebrew/bin/totonoi`。`go install` した場合は `$GOPATH/bin/totonoi` などに変更する。
- **出力形式**: `plain`（既定）または `structured`。
