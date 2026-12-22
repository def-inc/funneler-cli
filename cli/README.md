# Funnel CLI

Funnel CLI は、Go で作られた単一バイナリのクライアントです。現在は、今後の
CLI コマンドとローカル MCP サーバーで利用する OAuth ログイン基盤を提供しています。

## 開発

```bash
cd cli
go run ./cmd/funnel auth login
go run ./cmd/funnel auth status
go run ./cmd/funnel auth logout
go run ./cmd/funnel version
```

リリース版ではビルド時にバージョンが埋め込まれます。バージョンはリポジトリの
`cli/VERSION` で管理し、`main` に変更が入るとGitHub Actionsがリリースを自動作成します。
CLIをリリースするときは、CLIの変更と一緒に `cli/VERSION` を更新してください。

- `funnel version` は通信せず、インストール済みのバージョンを表示します。
- 通常コマンドやヘルプの更新通知は、TTY での実行時に GitHub Releases の確認結果を24時間再利用します。
  新しい版がある場合は標準エラーに表示します。色対応の端末では警告を黄色で表示します。
  色を無効にするには `NO_COLOR=1` を設定してください。
- `funnel version --json` と `funnel upgrade` は毎回 GitHub Releases を確認し、取得に成功すると通知用キャッシュを更新します。

キャッシュの保存先は macOS では `~/Library/Caches/funnel/update-check.json`、
Linux では `$XDG_CACHE_HOME/funnel/update-check.json`（既定は `~/.cache/funnel/update-check.json`）です。
`FUNNEL_NO_UPDATE_CHECK=1` または `--no-update-check` で通常の更新通知と
`version --json` の最新版確認を無効にできます。明示的な `upgrade` は引き続き通信します。

リリースアセットとCLIソースの公開先は、publicな
[`def-inc/funneler-cli`](https://github.com/def-inc/funneler-cli) リポジトリです。

AI やスクリプトから利用する場合は `--json` を指定してください。現在のバージョン、
最新版、更新の要否を機械可読な形式で取得できます。ネットワークエラーは
`update_check_error` フィールドで返されます。

```bash
funnel version --json
funnel upgrade --json
```

最新版への更新は、現在の OS・CPU 向けバイナリをダウンロードし、
`checksums.txt` の SHA-256 と照合してから実行ファイルを置き換えます。

```bash
funnel upgrade
```

ローカルの Funnel インスタンスを使用する場合は、`FUNNEL_BASE_URL` または
`--base-url` を指定します。

```bash
FUNNEL_BASE_URL=http://lvh.me:3002 go run ./cmd/funnel auth login
```

ローカル環境と本番環境を切り替える場合は、プロファイルを使用します。

```bash
FUNNEL_BASE_URL=http://lvh.me:3002 go run ./cmd/funnel --profile local auth login
FUNNEL_BASE_URL=http://lvh.me:3002 go run ./cmd/funnel --profile local auth status

FUNNEL_BASE_URL=https://funnelerapp.com go run ./cmd/funnel --profile production auth login
FUNNEL_BASE_URL=https://funnelerapp.com go run ./cmd/funnel --profile production auth status
```

フラグを渡さずにプロファイルを選択するには、`FUNNEL_PROFILE` を設定します。

```bash
export FUNNEL_PROFILE=local
export FUNNEL_BASE_URL=http://lvh.me:3002
funnel auth status
```

認証情報はプロファイルごとに個別に保存されます。プロファイルを指定しない場合は、
`default` プロファイルが使用されます。

## ローカルへのインストールと更新

現在のチェックアウトから CLI を Go の bin ディレクトリにインストールします。

```bash
cd cli
go install ./cmd/funnel
export PATH="$(go env GOPATH)/bin:$PATH"
funnel auth status
```

ローカルにインストールした開発版を更新するには、最新のソースを取得して、同じ
インストールコマンドをもう一度実行します。

```bash
git pull --ff-only
cd cli
go install ./cmd/funnel
```

または、`~/.local/bin` に明示的にインストールすることもできます。

```bash
mkdir -p ~/.local/bin
go build -o ~/.local/bin/funnel ./cmd/funnel
```

`go build` コマンドをもう一度実行すると、ローカルのバイナリが更新されます。

CI では `FUNNEL_ACCESS_TOKEN` を設定してください。ローカルでのログインよりも
こちらが優先されます。

CLI は利用可能な場合、認証情報を OS のキーチェーンに保存します。キーチェーンを
使用できない場合は、0600 の権限を設定した `~/.config/funnel/credentials.json` に
フォールバックします。

## Agent Skill

エージェントから CLI を操作する場合は、同梱の
[`skills/funneler/SKILL.md`](skills/funneler/SKILL.md) を読み込んでください。プロファイルと
対象テナントの確認、ID の解決、JSON 出力、公開・送信・削除前の明示的な確認、書き込み失敗時の
再試行前の状態確認を定義しています。評価ケースは [`skill-evals/cases/`](skill-evals/cases/)、
評価方法は [`skill-evals/README.md`](skill-evals/README.md) にあります。
レビュー用の日本語訳は [`skills/funneler/SKILL.ja.md`](skills/funneler/SKILL.ja.md) です。
エージェントがコマンドを探索するときは、`funnel <group> <subcommand> --agent --help` で
構造化された JSON help を取得できます。
Skill の自動評価は `cd skill-evals && make eval-self-test` で決定的に実行できます。
Anthropic API を使ったモデル評価は `cd skill-evals && make eval` で実行します。

Linux または macOS に最新リリースをインストールします。スクリプトは GitHub Releases
からバイナリと checksums.txt を取得し、SHA-256 を検証してから配置します。

```bash
curl -fsSL https://funnelerapp.com/install-cli | bash
```

特定のリリースをインストールするには `FUNNEL_VERSION=funnel-cli-v0.1.0` を設定します。
インストール先を変更するには `FUNNEL_INSTALL_DIR` を設定します。

対象プラットフォームごとに単一バイナリをビルドします。

```bash
GOOS=linux GOARCH=amd64 go build -o dist/funnel-linux-amd64 ./cmd/funnel
GOOS=darwin GOARCH=arm64 go build -o dist/funnel-darwin-arm64 ./cmd/funnel
GOOS=windows GOARCH=amd64 go build -o dist/funnel-windows-amd64.exe ./cmd/funnel
```

## ファネルの作成

## サイト設定

法務ページ、ドメイン、リダイレクト、お問い合わせを REST API 経由で操作できます。
機械可読な出力が必要な場合は `--json` を指定してください。

```bash
funnel site privacy-policy get --json
funnel site privacy-policy update --content '<h1>プライバシーポリシー</h1>'
funnel site terms-of-service get
funnel site specified-commercial-transaction get --json
funnel site domains list --json
funnel site redirects list --json
funnel site inquiries list --json
funnel tags list --json
funnel tags create --payload '{"name":"見込み客"}'
funnel tags update --id 3 --payload '{"name":"既存顧客"}'
funnel tags delete --id 3
funnel pricing-pages list --json
funnel corporate-mission update --content '<p>ミッション</p>'
funnel tenant update --payload '{"service_name":"新サービス"}'

funnel products list --json
funnel products create --name "入門講座" --price-name "無料プラン" --plan-type free
funnel products show --id 12 --json
funnel products update --id 12 --name "更新後の商品名"
funnel products delete --id 12
funnel prices list --product-id 12 --json
funnel prices create --product-id 12 --name "月額プラン" --amount 3000 --plan-type subscription --subscription-interval-unit month --subscription-interval-quantity 1
# prices list --json の uuid を指定
funnel prices update --uuid 12345678-abcd-4000-8000-123456789abc --name "更新後の価格"

funnel campaigns list --json
funnel campaigns create --name "春のキャンペーン" --campaign-type evergreen --deadline-days 3 --json
funnel campaigns update --id 12 --name "更新後のキャンペーン"
funnel campaigns delete --id 12
funnel webhooks list --json
funnel webhooks create --payload '{"url":"https://hooks.slack.com/services/T000/B000/XXX","memo":"通知"}' --json
funnel webhooks update --id 3 --payload '{"memo":"更新後の通知"}'
funnel webhooks delete --id 3
```

## ユーザーと受講登録

ユーザー管理と受講登録は REST API 経由で操作できます。CSV は Dashboard と同じ
インポート用フォーマットを使用します。

```bash
funnel users list --query "田中" --json
funnel users show --id 12 --json
funnel users create --email user@example.com --name "田中 太郎"
funnel users update --id 12 --name "田中 次郎"
funnel users delete --id 12
funnel users import --file users.csv --json
funnel enrollments list --user-id 12 --json
funnel enrollments create --user-id 12 --course-id 3
funnel enrollments delete --id 44
```

ファネルステップ種別カテゴリの ID を指定して、空のファネルを作成します。

```bash
funnel funnels create --name "リード獲得ファネル" --category-id 1
funnel funnels create --name "リード獲得ファネル" --category-id 1 --json
funnel funnels list --json
funnel funnels show --id 123
funnel funnels update --id 123 --name "更新後のファネル"
funnel funnels delete --id 123
```

作成結果には、後続の `pages create --funnel-id <ID>` で使えるファネル ID が含まれます。

## ページの作成

```bash
funnel auth login
funnel pages create --funnel-id 123 --name "登録ページ" --step-type optin_page --components page.json --json
funnel pages list --json
funnel pages show --id 456
funnel pages publish --id 456
funnel pages unpublish --id 456
funnel pages delete --id 456
```

トリガーとアクションも REST API 経由で操作できます。

```bash
funnel triggers list --page-id 456 --json
funnel triggers update --id 789 --name "フォーム送信後"
funnel triggers delete --id 789
funnel actions list --trigger-id 789 --json
funnel actions update --id 999 --name "タグを追加"
funnel actions delete --id 999
```

ページは下書きとして作成されます。`--components` を省略すると空のページを作成し、
`--components -` で標準入力から読み取ります。`--step-type` の既定値は `sales_page` です。
出力の `id` がページの ID です。

## ページの更新

```bash
funnel pages update --page-id 22 --components page.json --json
```

`--page-id` には `pages create` の出力の `id` を指定します。
下書きのコンポーネントを `--components` の内容で丸ごと置き換えます。残したいコンポーネントは
同じ `id` のままファイルに含めてください。`--components -` で標準入力から読み取ります。
公開済みのページでも変わるのは下書きだけで、公開中の内容はそのままです。

`ai_html` コンポーネントには Tailwind CSS v4 のクラスで装飾した HTML を書けます。登録フォームも
`<form>` として書けますが、送信先は指定できず (サーバーが付けます)、入力欄の `name` は
`user[email]` (必須) / `user[name]` / `user[first_name]` / `user[last_name]` / `user[tel]` に限られます。

`page.json` の例

```json
[
  {
    "id": "7eb96da1-d549-4d38-9c4e-d5daeaf88afb",
    "type": "heading",
    "version": 1,
    "config": { "text": "メールで最新情報を受け取る" }
  },
  {
    "id": "dedd8503-2eb7-48d1-b973-bf099d94e5fd",
    "type": "form",
    "version": 1,
    "config": { "label": "登録する" }
  }
]
```

## トリガーの追加

```bash
funnel triggers create --page-id 22 --json
funnel triggers create --page-id 22 --type form_submit --component-id 7eb96da1-d549-4d38-9c4e-d5daeaf88afb
funnel triggers create --page-id 22 --type purchase
funnel triggers create --page-id 22 --type event_booking_completed
```

`--page-id` には `pages create` の出力の `id` を指定します。`--type` の既定値は
`form_submit` です。

- `form_submit`: `--component-id` にフォーム (form コンポーネント、または `<form>` を含む ai_html) の
  `id` を指定します。省略するとページ内のすべてのフォームが対象になります。
- `purchase`: ページに商品と checkout コンポーネントが必要です。`--component-id` を省略すると
  ページの checkout コンポーネントを使います。
- `event_booking_completed`: ページで予約を受け付けるイベントが対象になります。

同じページに同じ種類・対象のトリガーは1つしか作れません。`--name` を省略すると種類に応じた名前が付きます。
出力の `id` がトリガーの ID です。

## アクションの追加

トリガーの Automation の末尾にアクションを1つ追加します。繰り返し実行すると、追加した順に連なります。

```bash
funnel actions create --trigger-id 7 --type add_tag --resource-id 3 --json
funnel actions create --trigger-id 7 --type register_step_mail --resource-id 12
funnel actions create --trigger-id 7 --type send_mail_to_user --subject "ようこそ" --from-email-id 1 --body "登録ありがとうございます"
```

`--trigger-id` には `triggers create` の出力の `id` を指定します。`--type` と `--resource-id` の対応は次のとおりです。

| `--type` | `--resource-id` |
| --- | --- |
| `register_step_mail` / `unregister_step_mail` | ステップメール (sequence) の ID |
| `add_tag` / `remove_tag` | タグの ID |
| `register_product` / `unregister_product` | 商品の ID |
| `register_course` / `unregister_course` | コースの ID |
| `start_campaign` | キャンペーンの ID |
| `send_webhook` | Webhook エンドポイントの ID |

メール送信 (`send_mail_to_user` / `send_mail_to_specific_email`) では `--resource-id` の代わりに `--subject`、
`--from-email-id` (送信元メールアドレスの ID)、`--body` (HTML 可) を指定します。
`send_mail_to_specific_email` では `--recipient-email` も必要です。`--name` を省略すると種類の名前が付きます。

## API

`funnels` / `pages` / `triggers` / `actions` の各コマンドは REST API (`/funnels`、`/workflow_pages`、
`/workflow_pages/{id}/triggers`、`/funnel_step_triggers/{id}/actions`) を OAuth アクセストークンで呼び出します。仕様は `/api-docs` を参照してください。
旧CLI・外部連携向けに `/funnel_steps` とその配下は同じ WorkflowPage API の別名として維持します。ページIDと `step_type` などの入出力は共通です。

## ニュースレターの作成

ニュースレターは下書きとして作成できます。本文は Markdown で指定し、ファイルから読み込むこともできます。

```bash
funnel broadcast-mails create \
  --subject "今週のお知らせ" \
  --content-file newsletter.md \
  --from-email-id 1 \
  --tag-id 3 \
  --scheduled-at "2026-12-20T10:00:00+09:00"
```

`--tag-id` は複数回指定できます。`newsletter create` と `newsletters create` も同じコマンドの別名です。

## ステップメールの作成

既存のシーケンスにステップメールを追加できます。本文は Markdown で指定し、遅延は必須です。

```bash
funnel sequence-mails create \
  --sequence-id 12 \
  --subject "登録ありがとうございます" \
  --content-file step-mail.md \
  --from-email-id 1 \
  --delay-amount 1 \
  --delay-unit days \
  --send-hours 10 \
  --send-minutes 0
```

`step-mail create` と `step-mails create` も同じコマンドの別名です。`--status ready` を指定すると準備完了状態で作成できます。

## メール関連リソース

各コマンドは REST API を呼び出します。`--json` を付けると API レスポンスをそのまま出力します。

```bash
funnel broadcasts list
funnel sequences list
funnel sequence-mails list --sequence-id 12
funnel emails list
funnel emails reconfirm --id 1
funnel sending-domains list
funnel sending-domains verify --id 1
```

`sequences`、`emails`、`sending-domains` では `list`、`get`、`create`、`update`、`delete` を利用できます（送信ドメインは `verify` も利用できます）。

## コース管理

`courses list` で取得した `id` は、アクションの `register_course` と `unregister_course` にも使えます。以下の ID は実際の作成結果に合わせて置き換えてください。全コマンドで `--json` が使えます。

```sh
funnel courses list --json
funnel courses create --name "入門講座" --description "全3回" --file cover.png
funnel courses show --id 10
funnel sections create --course-id 10 --name "第1章"
funnel sections list --course-id 10
funnel lessons create --section-id 20 --name "はじめに"
funnel lessons list --section-id 20
funnel lessons update --id 30 --submission-required=true
funnel lessons contents create --lesson-id 30 --type text --body "ようこそ"
funnel lessons contents create --lesson-id 30 --type embed --body '<iframe src="https://example.com"></iframe>'
funnel lessons contents create --lesson-id 30 --type video --file intro.mp4
funnel lessons contents create --lesson-id 30 --type pdf --file guide.pdf
funnel lessons contents create --lesson-id 30 --type resource --file examples.zip
funnel lessons contents list --lesson-id 30
funnel lessons contents update --id 41 --body "講座へようこそ"
funnel lessons contents sort --lesson-id 30 --ids 42,41,43,44,45
funnel lessons publish --id 30
funnel sections publish --id 20
funnel courses publish --id 10
funnel courses unpublish --id 10
```

- `courses`、`sections`、`lessons`、`lessons contents` の `show`、`update`、`delete` は対象の `--id` を指定します。親を削除すると配下の教材も削除されます。
- `sort` は `list` と同じ親を指定し、一覧の全 ID を希望順に `--ids` で渡します。例えば `funnel sections sort --course-id 10 --ids 21,20` です。
- `--file` はローカルファイルを multipart で API に送信します。コース画像は PNG、JPEG、WebP、GIF、動画は MP4（最大 1 GB）、PDF とリソースは各 20 MB までです。差し替えは `update --id 43 --file new.mp4` のように指定します。コンテンツの種類は変更できません。

### コース価格

価格は全操作で `--course-id` を指定します。個別の操作には一覧の `uuid` を使います。金額は円単位です。価格の作成では販売ファネルを自動作成しません。

```sh
funnel courses prices create --course-id 10 --name "通常" --plan-type onetime --amount 3000
funnel courses prices create --course-id 10 --name "月額" --plan-type subscription --amount 980 --subscription-interval-unit month --subscription-interval-quantity 1
funnel courses prices list --course-id 10 --json
funnel courses prices show --course-id 10 --uuid "$UUID"
funnel courses prices update --course-id 10 --uuid "$UUID" --name "早割"
funnel courses prices delete --course-id 10 --uuid "$UUID"
```

## イベント・スケジュール・予約

各コマンドは REST API を使います。`--json` でレスポンスをそのまま出力します。
以下の ID は例です。作成結果や一覧から取得した ID に置き換えてください。

```bash
# 月曜の受付時間を設定し、特定の日だけ時間を変更する（日曜が 0）
funnel schedules create --payload '{"name":"相談枠","availability_rules_attributes":[{"day_of_week":1,"start_time":"09:00","end_time":"12:00"}]}' --json
funnel schedules list --json
funnel schedules update --id 3 --payload '{"date_overrides_attributes":[{"override_date":"2030-01-07","is_available":true,"date_override_slots_attributes":[{"start_time":"14:00","end_time":"16:00"}]}]}' --json
funnel schedules get --id 3 --json

# 主催者はテナントのオーナー。種類は作成時に指定する
funnel events create --payload '{"name":"個別相談","event_kind":"meeting","schedule_id":3,"duration_minutes":30}' --json
funnel events create --payload '{"name":"説明会","event_kind":"webinar","event_occurrences_attributes":[{"starts_at":"2030-01-10T10:00:00+09:00","max_attendees":20}]}' --json
funnel events list --json
funnel events get --id 2 --json
funnel events update --id 2 --payload '{"published":true}' --json

# 予約一覧にはキャンセル済みも含む。開始時刻を変更すると終了時刻も再計算される
funnel bookings list --json
funnel bookings update --id 4 --payload '{"starts_at":"2030-01-07T14:30:00+09:00","notes":"日時変更"}' --json
funnel bookings cancel --id 4 --json
```

曜日ルール、日付別上書き、時間枠、ウェビナー開催日時は、各要素に `id` を付けると更新、
`id` と `"_destroy":true` を付けると削除できます。終日休みには `"is_available":false` を指定します。
予約の更新・キャンセル時に通知メールは送信されません。

```bash
funnel schedules update --id 3 --payload '{"date_overrides_attributes":[{"id":7,"is_available":false}]}' --json
funnel schedules update --id 3 --payload '{"date_overrides_attributes":[{"id":7,"_destroy":true}]}' --json
# イベントを削除すると関連する予約も削除される。使用中のスケジュールは削除不可
funnel events delete --id 2 --json
funnel schedules delete --id 3 --json
```
