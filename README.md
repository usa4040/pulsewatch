# PulseWatch

**Laravel for Go × Inertia v3 × React 19 × TypeScript × Tailwind CSS v4** で構築した、フルスタックの **Uptime Monitoring & Durable Incident Workflow** ポートフォリオアプリケーションです。

[![CI](https://github.com/usa4040/pulsewatch/actions/workflows/ci.yml/badge.svg)](https://github.com/usa4040/pulsewatch/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)
![Laravel for Go](https://img.shields.io/badge/Laravel_for_Go-v0.1.1-FF2D20?logo=laravel&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)

## 概要 (Overview)

**PulseWatch** は、公式にリリースされた **Laravel for Go (`go.laravel.com`)** のフルスタック機能を実践的に活用し、HTTPエンドポイントの死活監視・並行プローブ・SLA/レイテンシ可視化・Durable Workflowによる段階的インシデントエスカレーション・公開ステータスページまでを単一のGoバイナリ＋Inertia SPAで完結させた監視プラットフォームです。

### 主な特徴

- **Concurrent HTTP Probing (`task.Each` + `httpclient`)**: 複数エンドポイントを同時実行数制限付きゴルーチンで並列チェックし、ステータスコードおよびレスポンスボディのキーワード一致を検証。
- **Durable Incident Escalation Workflow (`go.laravel.com/workflow`)**: 連続失敗がしきい値を超えると自動でインシデントを起票し、`workflow.StartOnce` でエスカレーションワークフローを起動。`run.Sleep(15 * time.Minute)` 後に未対応（`investigating`）のままなら重要度を `major` へ引き上げ、タイムライン追記とエスカレーションメールを送信。
- **Auto-Recovery & Responder Timeline (`events` + `listeners` + `cache`)**: エンドポイント復旧時にオープン中のインシデントを自動クローズし、イベントリスナーが公開ステータスキャッシュを即時無効化。コンソール上からは Acknowledge / Note追記 / Resolve が可能。
- **Public Status Page & Rate-Limited JSON API**: 公開設定されたモニターのみを30本アップタイムバー・レイテンシ統計（AVG / P50 / P95）・直近タイムライン付きで公開。`/api/v1/status` および `/api/v1/monitors/{slug}` からレート制限付きJSONでも取得可能。
- **Zero-Config SQLite & PostgreSQL Dual Driver**: `sqlite.Driver` と `postgres.Driver` の両方を登録しており、ローカル開発ではDBサーバー不要のSQLiteで即座に起動・テスト可能。

---

## スクリーンショット (Screenshots)

### Public Status Page (`/`)
![Public Status Page](docs/screenshots/public-status.png)

### Monitoring Console (`/dashboard`)
![Monitoring Console](docs/screenshots/dashboard.png)

### Monitor Detail & Live Telemetry (`/monitors/{id}`)
![Monitor Detail](docs/screenshots/monitor-detail.png)

### Incident Escalation Timeline (`/incidents/{id}`)
![Incident Detail](docs/screenshots/incident-detail.png)

---

## アーキテクチャ (Architecture)

```mermaid
flowchart LR
    Browser["Inertia v3 + React 19 UI"] -->|HTTP / Session / CSRF| Router["Laravel Go Router (net/http)"]
    Scheduler["Scheduler & CLI (monitors:check-due)"] --> Probe["Concurrent Prober (task.Each + httpclient)"]
    Router --> Handlers["Resource Handlers & Policies"]
    Handlers -->|Manual Probe / Check All| Probe
    Probe -->|CheckResult & Monitor| DB[("SQLite / PostgreSQL")]
    Probe -->|Threshold Reached| Incident["Create Incident & IncidentOpened Event"]
    Incident --> Listener["Event Listener (Cache Invalidation)"]
    Incident --> Workflow["Durable Workflow: IncidentEscalation"]
    Workflow -->|1. Initial Alert| Mail["Laravel Mail (IncidentAlert)"]
    Workflow -->|2. Durable Sleep 15m| CheckAck{"Still Investigating?"}
    CheckAck -->|Yes| Escalate["Upgrade to Major + Escalation Mail"]
    CheckAck -->|No| Done["Complete Without Escalating"]
```

---

## Laravel for Go 機能マッピング

| Laravel for Go 機能 | 本プロジェクトでの実装箇所 | 役割 |
| --- | --- | --- |
| **Bootstrap & Dual Drivers** | [`bootstrap/app.go`](bootstrap/app.go) | `sqlite.Driver` / `postgres.Driver`、Middleware、Head設定、Inertia共有Propsの配線 |
| **Routing & Rate Limiting** | [`routes/web.go`](routes/web.go), [`routes/api.go`](routes/api.go) | Guest/Auth保護ルート、Named Routes、`middleware.ThrottlePerMinute(60)` |
| **Typed Validation** | [`handlers/monitors/monitors.go`](handlers/monitors/monitors.go), [`handlers/auth/`](handlers/auth/) | `r.Validate[T]()` / `r.Query[T]()`、`transform:"uppercase"`、`rule.In`/`rule.Between` |
| **ORM & Policies** | [`models/monitor.go`](models/monitor.go), [`models/incident.go`](models/incident.go) | `model:"belongs_to"`/`has_many`、`WithCount`、`auth.DenyAsNotFound()` によるマルチテナント隔離 |
| **Concurrency (`task`)** | [`actions/monitors.go`](actions/monitors.go), [`handlers/dashboard/dashboard.go`](handlers/dashboard/dashboard.go) | `task.Each` による並列エンドポイント監視、`task.Both` によるダッシュボード並列クエリ |
| **Durable Workflows** | [`workflows/incident_escalation.go`](workflows/incident_escalation.go) | `workflow.StartOnce`、`run.Do`、`run.Sleep(15*time.Minute)`、`run.Step` |
| **Events, Listeners & Cache** | [`events/incidents.go`](events/incidents.go), [`listeners/incidents.go`](listeners/incidents.go) | `event.Dispatch` と `cache.Remember` / `cache.Forget` 連携 |
| **Mail & HTML Views** | [`mails/incident_alert.go`](mails/incident_alert.go), [`resources/views/mails/incident-alert.html`](resources/views/mails/incident-alert.html) | `mail::layout` / `mail::panel` / `mail::button` を用いたアラートメール |
| **Console & Scheduler** | [`commands/check_due_monitors.go`](commands/check_due_monitors.go), [`commands/schedule.go`](commands/schedule.go) | `monitors:check-due` コマンド、毎分スケジュール、ワーカー復旧 (`workflow:recover`) |
| **Inertia v3 Frontend** | [`resources/js/pages/`](resources/js/pages/), [`resources/js/components/`](resources/js/components/) | React 19 `<Form>`・`<Link>`・`usePage().flash`・カスタムSVGレイテンシチャート |
| **Full-Stack Testing** | [`tests/feature/`](tests/feature/) | `laraveltest.RefreshDatabase`、`httpclienttest`、`workflowtest`、`eventtest`、`mailtest`、`client.Travel` |

---

## クイックスタート (Quick Start)

### 必要環境

- **Go 1.27+**
- **Node.js 22+ / 24+** (`npm`)

### ローカル起動手順（3ステップ）

```bash
# 1. 環境設定ファイルの作成とアプリケーションキー生成
cp .env.example .env
go run . key:generate

# 2. フロントエンドビルドとマイグレーション＋デモデータ投入
npm install
npm run build
go run . migrate:fresh --force
go run . db:seed --force

# 3. サーバー起動
go run .
```

ブラウザで [http://127.0.0.1:8000](http://127.0.0.1:8000) を開きます。

### デモアカウント

ログイン画面 (`/login`) の **Try Demo Account** ボタンから1クリックでログインできます。

- **Email**: `demo@pulsewatch.dev`
- **Password**: `password`

---

## Public JSON API

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/v1/status` | 公開モニター全体のサマリー・直近チェック・稼働状況を取得 |
| `GET` | `/api/v1/monitors/{slug}` | 指定した公開モニターの詳細・レイテンシ統計・直近20件のチェック結果を取得 |
| `GET` | `/up` | アプリケーションヘルスチェック |

---

## テスト & 品質チェック (Verification)

```bash
# Go static analysis & race-enabled feature/workflow test suite
go vet ./...
go test -race -v ./...

# Frontend TypeScript check, Vite Plus lint/format check, and production build
npm run types:check
npm run check
npm run build
```

## License

MIT License
