# totonoi

macOS の音声入力で入れた文字列から「あー」「えーと」などのフィラーや言い直しを取り除き、AI エージェント（Cursor など）に渡すプロンプトとして整える Go 製 CLI です。どのアプリからでもホットキー1つで使えるよう、Raycast 拡張も同梱しています。

構成と運用は [komapotter/go-git-aico](https://github.com/komapotter/go-git-aico) に合わせています。

## インストール

### go install

```sh
go install github.com/komapotter/totonoi/cmd/totonoi@latest
```

実行ファイルは `$GOPATH/bin`（未設定なら `~/go/bin`）に入ります。

### Homebrew

go-git-aico と同様、まずは `go install` で配布します。Homebrew から入れる場合は、別途 tap リポジトリ `komapotter/homebrew-totonoi` が必要です（このリポジトリからは tap へ書き込みません）。

tap を用意したあと:

```sh
brew tap komapotter/totonoi
brew install totonoi
```

Apple Silicon ではバイナリは `/opt/homebrew/bin/totonoi` に入ります（Raycast 拡張の既定パス）。

tap 側の formula 例（`Formula/totonoi.rb`）:

```ruby
class Totonoi < Formula
  desc "Clean fillers from speech-to-text and format as a prompt"
  homepage "https://github.com/komapotter/totonoi"
  url "https://github.com/komapotter/totonoi/archive/refs/tags/v0.1.0.tar.gz"
  sha256 "REPLACE_ME"
  license "MIT"
  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/totonoi"
  end

  test do
    system bin/"totonoi", "version"
  end
end
```

`sha256` はリリース tarball のチェックサムに置き換えてください。

## 認証

API キーは環境変数（CI や一時的な上書き）か、OS のセキュアストアに置けます。

- macOS: Keychain
- Linux: Secret Service（利用できる場合）
- Windows: Credential Manager (Wincred)

macOS では、初回の Keychain アクセスで許可ダイアログが出ることがあります。

```sh
totonoi auth register              # OpenAI API キーを貼り付け（エコーなし）
totonoi auth status                # 登録の有無だけ表示（キー自体は出さない）
totonoi auth remove
```

`login` / `logout` は使いません。コマンドは **register** / **remove** / **status** です。

API キーを設定ファイルには書きません。

### 資格情報の解決順

整形時のキー解決順は go-git-aico と同じです。

1. 環境変数 `OPENAI_API_KEY` があればそれを使う
2. なければ OS のキーリング
3. どちらも無ければ `totonoi auth register` を案内するエラー

環境変数だけの運用も、`auth register` なしで動きます。

## CLI の使い方

```sh
pbpaste | totonoi | pbcopy
totonoi "えーと、あのー、ログイン画面のバグを直してほしくて、あ、違う、サインアップ画面です"
totonoi --format structured < input.txt
totonoi version
```

- 入力: 引数。無ければ標準入力。空入力はエラーです。
- 出力: 標準出力には整形結果だけを出します。スピナーやログは標準エラーです。
- `--format plain`（既定）: プレーンなプロンプト
- `--format structured`: 目的・背景・要件・期待する出力などの見出し付き Markdown
- `--clipboard` / `-c`: 結果を `pbcopy` にも渡す

### 環境変数

キーリングに登録済みなら、これらは任意です。

- `OPENAI_API_KEY`: OpenAI API キー（`totonoi auth register` 済みなら不要）
- `OPENAI_MODEL`: モデル（既定: `gpt-6-luna`）。`--model` でも上書きできます
- `OPENAI_TEMPERATURE`: 温度（既定: `0.1`）。`OPENAI_REASONING_EFFORT` が `none` でない推論モデルではリクエストから省略します
- `OPENAI_MAX_TOKENS`: `max_completion_tokens` に対応（既定: `2048`）
- `OPENAI_REASONING_EFFORT`: 推論モデル向け（既定: `low`）。`none` / `low` / `medium` / `high` / `xhigh` / `max`

## 実 API キーでの動作確認

キーを登録するか環境変数に入れたうえで:

```sh
echo "えーと、あのー、テストです" | totonoi
```

標準出力に、フィラーを除いた短い文（例: `テストです`）だけが返れば成功です。標準出力にスピナーやログが混ざらないことも確認してください。

## Raycast での使い方

1. CLI をインストールし、`totonoi auth register` でキーを保存する
2. 拡張を開発モードで入れる（[raycast/README.md](raycast/README.md)）:

   ```sh
   cd raycast
   npm install
   npm run dev
   ```

3. Raycast の設定でコマンド「プロンプトに整える」にホットキーを割り当てる
4. 拡張の Preferences で `totonoi` のパスを確認する（既定: `/opt/homebrew/bin/totonoi`）

想定フロー:

1. Cursor のチャット欄などで macOS の音声入力（fn を2回）で話す
2. 入力された文字列を選択し、Raycast の「プロンプトに整える」を実行する
3. 選択範囲が整形後のプロンプトに置き換わる

選択テキストが取れないときはクリップボードを使います。失敗時はトーストでエラーを出します。

テキストエリアに入力してから整形し、前面アプリへ貼り付けるコマンド「プロンプトに整える（入力）」もあります。音声入力を Raycast のフォーム上で使いたいときに便利です。

## macOS の音声入力の設定

1. **システム設定 → キーボード → 音声入力** をオンにする
2. ショートカットを **fn キーを2回押す**（または好みのキー）にする
3. 言語を **日本語** にする（英語で話す場合は英語）
4. **自動句読点** をオンにする

入力したい場所にフォーカスを置き、fn を2回押して話します。入力が終わったらもう一度 fn を2回押すか、無音で確定します。その文字列を選択して totonoi（または Raycast コマンド）に渡します。

録音ファイルからの文字起こしは今回の対象外です。CLI 内部は「入力 → 整形 → 出力」に分けてあり、あとから音声ファイル入力と OpenAI の文字起こし API を足しやすい構造にしています。

## GitHub Actions lockfile

ワークフローは [gh actions-lock](https://github.com/github/gh-actions-lock) が生成する `.github/workflows/actions.lock` で固定します。GitHub Actions はタグが今指しているコミットではなく、lockfile に記録されたコミットを実行します。

拡張を一度入れ、ワークフロー追加や `uses:` の変更のたびに lockfile を作り直してください。

```sh
gh extension install github/gh-actions-lock
gh actions-lock
```

lockfile は手で編集しないでください。機械生成のファイルをワークフロー変更と一緒にコミットします。CI は pull request と `main` への push で `gh actions-lock --verify` を回します。

### ルールセット（`verify` を必須チェックにする）

`actions-lock-verify` ワークフローの job 名 `verify` を、デフォルトブランチの必須ステータスにします。適用はリポジトリ管理者が行ってください（この README に載せるだけで、エージェントは実行しません）。

```bash
gh api -X POST repos/komapotter/totonoi/rulesets --input - <<'EOF'
{
  "name": "main: require actions-lock-verify",
  "target": "branch",
  "enforcement": "active",
  "conditions": { "ref_name": { "include": ["~DEFAULT_BRANCH"], "exclude": [] } },
  "bypass_actors": [
    { "actor_id": 5, "actor_type": "RepositoryRole", "bypass_mode": "always" }
  ],
  "rules": [
    { "type": "required_status_checks",
      "parameters": {
        "strict_required_status_checks_policy": false,
        "required_status_checks": [
          { "context": "verify", "integration_id": 15368 }
        ]
      } }
  ]
}
EOF
```
