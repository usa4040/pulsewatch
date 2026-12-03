# PulseWatch

**Laravel for Go × Inertia v3 × React 19 × TypeScript × Tailwind CSS v4** で構築した、フルスタックの **アップタイム監視＆インシデントエスカレーションプラットフォーム** です。

[![CI](https://github.com/usa4040/pulsewatch/actions/workflows/ci.yml/badge.svg)](https://github.com/usa4040/pulsewatch/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)
![Laravel for Go](https://img.shields.io/badge/Laravel_for_Go-v0.1.1-FF2D20?logo=laravel&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)

## 概要

**PulseWatch** は、公式にリリースされた **Laravel for Go (`go.laravel.com`)** のフルスタック機能を実践的に活用し、HTTPエンドポイントの死活監視・並列プローブ・SLA/レイテンシ可視化・Durable Workflow による段階的インシデントエスカレーション・公開ステータスページまでを単一の Go バイナリ＋Inertia SPA で完結させた監視プラットフォームです。

## 主な特徴

- **並列 HTTP プロービング (`task.Each` + `httpclient`)**: 複数の監視対象エンドポイントを同時実行数制限付きゴルーチンで並列チェックし、期待する HTTP ステータスコードおよびレスポンスボディのキーワード一致を検証します。
- **永続インシデントエスカレーション (`go.laravel.com/workflow`)**: 連続失敗がしきい値に達すると自動でインシデントを起票し、`workflow.StartOnce` でエスカレーションワークフローを起動します。`run.Sleep(15 * time.Minute)` の永続待機後に未確認（`investigating`）のままなら重要度を「重大（`major`）」へ引き上げ、タイムライン追記と再通知メールを送信します。
- **自動復旧＆対応タイムライン (`events` + `listeners` + `cache`)**: エンドポイントが正常応答に復帰するとオープン中のインシデントを自動的に解決済みへ更新し、イベントリスナーが公開ステータスキャッシュを即時無効化します。管理画面からは「対応開始」「メモ追記」「解決済み」の操作が可能です。
- **公開ステータスページ＆レート制限付き JSON API**: 公開設定されたモニターのみを、直近30回分の稼働バー・レイテンシ統計（平均 / P50 / P95）・直近インシデント履歴とともに公開します。`/api/v1/status` および `/api/v1/monitors/{slug}` からレート制限付き JSON としても取得できます。
- **ゼロ設定 SQLite ＆ PostgreSQL デュアルドライバ**: `sqlite.Driver` と `postgres.Driver` の両方を登録しており、ローカル開発やテストでは DB サーバー不要の SQLite ですぐに起動できます。

---

## スクリーンショット

### 公開ステータスページ (`/`)
![公開ステータスページ](docs/screenshots/public-status.png)

### 監視コンソール (`/dashboard`)
![監視コンソール](docs/screenshots/dashboard.png)

### モニター詳細・レイテンシ推移 (`/monitors/{id}`)
![モニター詳細](docs/screenshots/monitor-detail.png)

### インシデントタイムライン (`/incidents/{id}`)
![インシデント詳細](docs/screenshots/incident-detail.png)

---

## アーキテクチャ

```mermaid
flowchart LR
    Browser["Inertia v3 + React 19 UI（日本語コンソール）"] -->|HTTP / Session / CSRF| Router["Laravel Go ルーター (net/http)"]
    Scheduler["スケジューラ & CLI (monitors:check-due)"] --> Probe["並列プローバー (task.Each + httpclient)"]
    Router --> Handlers["リソースハンドラ & 認可ポリシー"]
    Handlers -->|手動チェック / 一括チェック| Probe
    Probe -->|CheckResult & Monitor 更新| DB[("SQLite / PostgreSQL")]
    Probe -->|連続失敗しきい値を超過| Incident["インシデント自動起票 & IncidentOpened 発火"]
    Incident --> Listener["イベントリスナー（公開キャッシュ無効化）"]
    Incident --> Workflow["Durable Workflow: IncidentEscalation"]
    Workflow -->|1. 初回アラート送信| Mail["Laravel Mail (IncidentAlert)"]
    Workflow -->|2. 15分間の永続スリープ| CheckAck{"未対応（調査中）のままか？"}
    CheckAck -->|はい| Escalate["重要度を「重大」へ引上げ + 再通知メール"]
    CheckAck -->|いいえ| Done["エスカレーションせず完了"]
```

---

## Laravel for Go 機能マッピング

| Laravel for Go 機能 | 実装ファイル | 役割 |
| --- | --- | --- |
| **ブートストラップ＆DBドライバ** | [`bootstrap/app.go`](bootstrap/app.go) | `sqlite.Driver` / `postgres.Driver`、ミドルウェア、Head 設定、Inertia 共有 Props の配線 |
| **ルーティング＆レート制限** | [`routes/web.go`](routes/web.go), [`routes/api.go`](routes/api.go) | ゲスト/認証保護ルート、Named Routes、`middleware.ThrottlePerMinute(60)` |
| **型付きバリデーション** | [`handlers/monitors/monitors.go`](handlers/monitors/monitors.go), [`handlers/auth/`](handlers/auth/) | `r.Validate[T]()` / `r.Query[T]()`、`transform:"uppercase"`、`rule.In` / `rule.Between` |
| **ORM ＆ 認可ポリシー** | [`models/monitor.go`](models/monitor.go), [`models/incident.go`](models/incident.go) | `model:"belongs_to"` / `has_many`、`WithCount`、`auth.DenyAsNotFound()` によるテナント隔離 |
| **並列処理 (`task`)** | [`actions/monitors.go`](actions/monitors.go), [`handlers/dashboard/dashboard.go`](handlers/dashboard/dashboard.go) | `task.Each` による並列エンドポイント監視、`task.Both` によるダッシュボード並列クエリ |
| **永続ワークフロー** | [`workflows/incident_escalation.go`](workflows/incident_escalation.go) | `workflow.StartOnce`、`run.Do`、`run.Sleep(15*time.Minute)`、`run.Step` |
| **イベント＆キャッシュ** | [`events/incidents.go`](events/incidents.go), [`listeners/incidents.go`](listeners/incidents.go) | `event.Dispatch` と `cache.Remember` / `cache.Forget` 連携 |
| **メール＆HTMLテンプレート** | [`mails/incident_alert.go`](mails/incident_alert.go), [`resources/views/mails/incident-alert.html`](resources/views/mails/incident-alert.html) | `mail::layout` / `mail::panel` / `mail::button` を用いたアラートメール |
| **CLI ＆ スケジューラ** | [`commands/check_due_monitors.go`](commands/check_due_monitors.go), [`commands/schedule.go`](commands/schedule.go) | `monitors:check-due` コマンド、毎分スケジュール実行、ワーカー復旧 (`workflow:recover`) |
| **Inertia v3 フロントエンド** | [`resources/js/pages/`](resources/js/pages/), [`resources/js/components/`](resources/js/components/) | React 19 `<Form>`・`<Link>`・`usePage().flash`・SVG レイテンシチャート |
| **統合テスト** | [`tests/feature/`](tests/feature/) | `laraveltest.RefreshDatabase`、`httpclienttest`、`workflowtest`、`eventtest`、`mailtest`、`client.Travel` |

---

## クイックスタート

### 必要環境

- **Go 1.27+**
- **Node.js 22+ / 24+** (`npm`)

### ローカル起動手順（3ステップ）

```bash
# 1. 環境設定ファイルの作成とアプリケーションキー生成
cp .env.example .env
go run . key:generate

# 2. フロントエンドビルド・マイグレーション・デモデータ投入
npm install
npm run build
go run . migrate:fresh --force
go run . db:seed --force

# 3. サーバー起動
go run .
```

ブラウザで [http://127.0.0.1:8000](http://127.0.0.1:8000) を開きます。

### デモアカウント

ログイン画面 (`/login`) の **「デモでログイン」** ボタンから1クリックで管理コンソールを体験できます。

- **メールアドレス**: `demo@pulsewatch.dev`
- **パスワード**: `password`

---

## 公開 JSON API

| メソッド | エンドポイント | 説明 |
| --- | --- | --- |
| `GET` | `/api/v1/status` | 公開モニター全体のサマリー・直近チェック・稼働状況を取得 |
| `GET` | `/api/v1/monitors/{slug}` | 指定した公開モニターの詳細・レイテンシ統計・直近20件のチェック結果を取得 |
| `GET` | `/up` | アプリケーションヘルスチェック |

---

## テスト・品質チェック

```bash
# Go 静的解析およびレース検出付き統合テスト
go vet ./...
go test -race -v ./...

# フロントエンド TypeScript 型チェック・Vite Plus Lint/Format・ビルド
npm run types:check
npm run check
npm run build
```

## ライセンス

MIT License
