# Funneler CLI Skill（日本語レビュー版）

これはレビュー用の日本語訳です。エージェントが読み込む正本は
[`SKILL.md`](SKILL.md)（英語版）です。英語版と内容を同期してください。

## 発動と discovery-first

この Skill は `funneler`、`funnel CLI`、ファネル、ファネルページ、ニュースレター、ステップメール、
コース管理、予約管理、配信メールなどの依頼で発動します。

実行前に、依頼に最も近い leaf command の構造化ヘルプを確認します。

```bash
funnel <group> <subcommand> --agent --help
```

leaf が不明な場合だけ親、最後に `funnel --agent --help` を使います。`path`、`usage`、`flags`、
`subcommands` を正本とし、Skill の例から flag、ID、payload、alias を推測してはいけません。

## 対象

この Skill は `funnel` コマンドラインクライアントを使うタスクで利用します。
Skill の名前は `funneler` ですが、実行するバイナリ名は `funnel` です。

CLI は、認証済みテナントのファネル、ワークフローページ、トリガー、アクション、キャンペーン、
商品、コース、ユーザー、受講登録、サイト設定、スケジュール、イベント、予約、タグ、Webhook、
メール関連リソースを読み取り・変更できます。ログイン状態の確認と CLI のアップグレードもできます。

`funnel --help` にない API エンドポイントや操作を推測してはいけません。CLI で対応できない操作は、
未レビューの HTTP リクエストに切り替えず、制限として報告します。

## 前提条件

1. `funnel version` でバイナリの存在を確認する。
2. ローカル開発では `cli/` から `go run ./cmd/funnel ...` を実行するか、
   `go install ./cmd/funnel` でインストールする。
3. API 操作の前に `funnel auth status` で認証状態を確認する。
4. 複数のテナントや環境がある場合は `--profile` または `FUNNEL_PROFILE` を使う。
   非本番環境には `--base-url` または `FUNNEL_BASE_URL` を使う。既定のプロファイルや URL が
   正しい対象だと仮定してはいけない。
5. スクリプトやエージェントの確認では `--json` を付ける。人間向けの要約ではなくレスポンスの
   ID を後続操作に使う。

CI では `FUNNEL_ACCESS_TOKEN` をブラウザログインの代わりに使える場合がありますが、値を表示・読み取り・
要求してはいけません。profile と base URL の選択は引き続き確認します。

`funnel auth login` は OAuth ログインフローを開始し、`funnel auth logout` は選択中のプロファイルの
認証情報を削除します。アクセストークン、リフレッシュトークン、API キーをチャットに貼るよう求めては
いけません。

## 安全ルール

- すべての変更前に、プロファイル、ベース URL、テナント、対象リソースを特定する。
- 一覧や詳細取得で名前を安定した ID に解決し、ID を推測しない。他テナントの ID を再利用しない。
- 書き込み前に、実行するコマンド、対象 ID、内容または payload の要約、想定される効果を示す。
  依頼でその変更が明確に承認されていない場合は、直前に明示的な確認を得る。
- 作成・更新は下書きを作る場合も書き込みとして扱う。成功後は `--json` で再取得し、ID と状態を報告する。
- `publish`、`send`、`delete`、コースやレッスンの公開、予約キャンセル、サブスクリプション解約、
  公開ページや連絡先に影響する操作の直前には必ず確認を得る。対象範囲、宛先、取り消し可能性を含める。
- ページ更新は下書きのコンポーネント配列全体を置き換える。残すコンポーネントの ID を維持し、
  書き込み前に現在のページを確認する。
- 書き込みが失敗した場合、結果は不明として扱う。再試行前に対象と一覧を確認し、作成・更新・送信・公開・
  削除を自動的に繰り返さない。
- 認証情報や、不要な個人情報をログ、プロンプト、生成ファイルに出力しない。

## 基本ワークフロー

### テナントと対象を確認する

```bash
funnel auth status
funnel tenant get --json
funnel funnels list --json
funnel funnels show --id <funnel-id> --json
funnel pages list --json
funnel pages show --id <page-id> --json
```

入れ子になったリソースは、ファネル → ページ → トリガー → アクション、コース → セクション →
レッスン → コンテンツ、シーケンス → シーケンスメールの順に親を解決します。価格には数値 ID ではなく、
一覧から取得した `uuid` を使います。
名前が複数一致した場合は停止し、ユーザーに ID を選んでもらいます。複数件を暗黙に更新してはいけません。

### ページの下書きを更新して公開する

1. `funnel pages show --id <page-id> --json` で現在のページを読む。
2. 完全なコンポーネント配列を準備し、変更内容を要約する。
3. 確認後に `funnel pages update --page-id <page-id> --components <file> --json` を実行する。
4. ページを再取得して下書きを確認する。
5. 別の確認を得てから `funnel pages publish --id <page-id> --json` を実行する。
6. 再取得して公開状態を報告する。`unpublish` も公開ページへの影響を説明してから実行する。

大きい、または shell の影響を受けやすいコンポーネント JSON には `--components -` と標準入力を使います。
JSON に秘密情報や未確認の shell 展開を入れてはいけません。

### メールを準備して送信する

ニュースレターには `broadcast-mails`、シーケンスメールには `sequence-mails` を使います。まず送信元、
下書き、タグ、シーケンス、宛先範囲を確認します。

```bash
funnel emails list --json
funnel tags list --json
funnel broadcast-mails list --json
funnel broadcast-mails get --id <broadcast-id> --json
funnel sequence-mails list --sequence-id <sequence-id> --json
```

下書きを作成または更新し、件名と本文の簡潔なプレビューを示して保存結果を確認します。予約送信も外部への
副作用です。`broadcast-mails send` の前に、ブロードキャスト ID、送信元、タグまたは対象者、件名、送信時刻を
確認します。`status=ready` だけで送信してよいと判断してはいけません。

複数行のメール本文には `--content-file` を使います。送信元は `emails list`、宛先はブロードキャスト詳細で確認します。

### 自動化を管理する

```bash
funnel triggers list --page-id <page-id> --json
funnel actions list --trigger-id <trigger-id> --json
```

変更前にトリガー、アクション種別、リソース ID、およびメール送信、タグ操作、商品・コース登録、キャンペーン開始、
Webhook 呼び出しの有無を説明します。作成・更新・削除の前には確認を得ます。

## コマンド一覧

| 分野 | 読み取り | 書き込み・副作用操作 |
| --- | --- | --- |
| 認証 | `auth status` | `auth login`, `auth logout` |
| ファネル | `funnels list`, `show` | `create`, `update`, `delete` |
| ページ | `pages list`, `show` | `create`, `update`, `publish`, `unpublish`, `delete` |
| 自動化 | `triggers list`, `actions list` | `triggers/actions create`, `update`, `delete` |
| メール | `emails list`, `broadcast-mails list/get`, `sequence-mails list` | create/update/delete/send、ドメイン `verify`、メール `reconfirm` |
| コース | courses、sections、lessons、contents の list/show | create/update/delete/sort/publish/unpublish |
| 商品 | `products`, `prices`, `campaigns` の list/show | create/update/delete |
| ユーザー | `users list/show`, `enrollments list` | user import/create/update/delete、enrollment create/delete |
| 予約 | `schedules`, `events`, `bookings` の list/get | create/update/delete、booking cancel |
| 請求 | `orders list/show`, `subscriptions list/show` | `subscriptions cancel` |
| 設定 | サイト・法務ページ、タグ、Webhook、テナント、価格ページ | update/create/delete |

全コマンドで次のグローバルオプションを使えます。

```bash
funnel --profile <profile> --base-url <url> --json <command>
```

自動処理では `--json` を使います。`--no-update-check` を付けると、自動化中の更新確認ネットワーク通信を
避けられます。

## トラブルシューティング

- 認証情報がない、または期限切れの場合は `funnel auth status` を実行し、選択中のプロファイルで
  `funnel auth login` を完了するようユーザーに依頼する。
- テナントや環境が違う場合は停止し、プロファイルと URL を示して対象を解決し直す。別テナントへ黙って再試行しない。
- `401` / `403` は認証または権限エラーとして報告する。トークンを求めず、書き込みを自動再試行しない。
- `404` は親 ID と子 ID を選択中のテナントで確認する。他プロファイルの ID が典型的な原因である。
- `422` やバリデーションエラーはフィールド単位で示し、入力を直したうえで変更の再確認を得る。
- 書き込み中のネットワークエラーや 5xx は、サーバーが受理済みの可能性があるため状態を確認してから再試行する。
- JSON の解析に失敗した場合はローカル診断用に生の出力を保持し、同じ読み取りコマンドだけを再実行する。
  不明なレスポンスを成功として報告しない。

現在の CLI は API エラーを `<operation>: <error>` または `<operation>: HTTP <status>` のような
人間向けテキストで返します。安定したエラー envelope だと仮定せず、診断情報として扱います。

## 完了チェック

完了を報告する前に、次を確認します。

- 選択中のプロファイルとベース URL
- 返却された対象 ID と親子関係
- 読み取りコマンドで確認した最終状態
- メール、公開、キャンセル、削除では対象範囲と結果
- 確認または認証が不足して実行しなかった操作
