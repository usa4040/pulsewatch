import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { MonitorStatusBadge } from '../../components/StatusBadge';
import { UptimeBars } from '../../components/UptimeBars';
import { AppLayout } from '../../layouts/AppLayout';
import type { MonitorWithSummary, StatusSummary } from '../../types/pulsewatch';
import { formatRelativeTime } from '../../types/pulsewatch';

interface DashboardIndexProps {
    monitors: MonitorWithSummary[];
    summary: StatusSummary;
    kpis: {
        overall_uptime_pct: number;
        avg_latency_ms: number;
    };
    filters: {
        search: string;
        status: string;
    };
}

const statusTabs = [
    { key: 'all', label: 'すべて' },
    { key: 'up', label: '稼働中' },
    { key: 'down', label: '障害発生' },
    { key: 'paused', label: '一時停止' },
] as const;

export default function DashboardIndex({ monitors, summary, kpis, filters }: DashboardIndexProps) {
    const [search, setSearch] = useState(filters.search ?? '');
    const [status, setStatus] = useState(filters.status || 'all');
    const [checkingAll, setCheckingAll] = useState(false);

    function applyFilter(nextSearch: string, nextStatus: string) {
        router.get(
            '/dashboard',
            {
                search: nextSearch || undefined,
                status: nextStatus !== 'all' ? nextStatus : undefined,
            },
            { preserveState: true, replace: true },
        );
    }

    function handleCheckAll() {
        setCheckingAll(true);
        router.post(
            '/monitors/check-all',
            {},
            {
                onFinish: () => setCheckingAll(false),
            },
        );
    }

    return (
        <AppLayout>
            <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">監視コンソール</h1>
                    <p className="mt-1 text-sm text-slate-400">
                        リアルタイム HTTP ヘルスプローブ、並列一括チェック、SLA テレメトリを管理します。
                    </p>
                </div>

                <div className="flex flex-wrap items-center gap-3">
                    <button
                        type="button"
                        onClick={handleCheckAll}
                        disabled={checkingAll}
                        className="rounded-lg border border-slate-700 bg-slate-900 px-4 py-2 text-xs font-semibold text-slate-100 transition hover:bg-slate-800 disabled:opacity-60"
                    >
                        {checkingAll ? '並列プローブ実行中...' : 'すべて今すぐチェック'}
                    </button>
                    <Link
                        href="/monitors/create"
                        className="rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-slate-950 transition hover:bg-emerald-400"
                    >
                        + 新規モニター
                    </Link>
                </div>
            </div>

            <div className="mt-6 grid gap-4 sm:grid-cols-4">
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">登録モニター数</p>
                    <div className="mt-1 flex items-baseline gap-2">
                        <span className="font-mono text-2xl font-semibold text-white">{summary.total}</span>
                        <span className="font-mono text-xs text-emerald-400">{summary.up} 稼働</span>
                        {summary.down > 0 && (
                            <span className="font-mono text-xs text-rose-400">{summary.down} 障害</span>
                        )}
                    </div>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">全体稼働率</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-emerald-400">
                        {kpis.overall_uptime_pct.toFixed(2)}%
                    </p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">平均レイテンシ</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-white">{kpis.avg_latency_ms}ms</p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">対応中インシデント</p>
                    <div className="mt-1 flex items-center justify-between">
                        <span
                            className={`font-mono text-2xl font-semibold ${
                                summary.active_incidents > 0 ? 'text-rose-400' : 'text-emerald-400'
                            }`}
                        >
                            {summary.active_incidents}
                        </span>
                        <Link href="/incidents" className="text-xs text-slate-400 hover:text-white">
                            一覧を見る →
                        </Link>
                    </div>
                </div>
            </div>

            <div className="mt-6 flex flex-col gap-3 rounded-xl border border-slate-800 bg-slate-900/50 p-3 sm:flex-row sm:items-center sm:justify-between">
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        applyFilter(search, status);
                    }}
                    className="flex flex-1 items-center gap-2"
                >
                    <input
                        type="search"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="モニター名または URL で絞り込み..."
                        className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none sm:max-w-xs"
                    />
                    <button
                        type="submit"
                        className="rounded-lg border border-slate-700 px-3 py-1.5 text-xs font-medium text-slate-200 hover:bg-slate-800"
                    >
                        検索
                    </button>
                </form>

                <div className="flex flex-wrap items-center gap-1.5">
                    {statusTabs.map((tab) => (
                        <button
                            key={tab.key}
                            type="button"
                            onClick={() => {
                                setStatus(tab.key);
                                applyFilter(search, tab.key);
                            }}
                            className={`rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                                status === tab.key
                                    ? 'bg-slate-800 text-white'
                                    : 'text-slate-400 hover:bg-slate-900 hover:text-slate-200'
                            }`}
                        >
                            {tab.label}
                        </button>
                    ))}
                </div>
            </div>

            <div className="mt-6 space-y-3">
                {monitors.length === 0 ? (
                    <div className="rounded-2xl border border-dashed border-slate-800 bg-slate-900/40 p-12 text-center">
                        <p className="text-sm text-slate-300">条件に一致するモニターがありません。</p>
                        <Link
                            href="/monitors/create"
                            className="mt-4 inline-block rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-slate-950 hover:bg-emerald-400"
                        >
                            最初のモニターを作成
                        </Link>
                    </div>
                ) : (
                    monitors.map((monitor) => (
                        <div
                            key={monitor.id}
                            className="rounded-2xl border border-slate-800/90 bg-slate-900/60 p-5 transition hover:border-slate-700"
                        >
                            <div className="flex flex-col justify-between gap-4 lg:flex-row lg:items-center">
                                <div className="min-w-0 space-y-1">
                                    <div className="flex flex-wrap items-center gap-2.5">
                                        <Link
                                            href={`/monitors/${monitor.id}`}
                                            className="text-base font-semibold text-white hover:text-emerald-300"
                                        >
                                            {monitor.name}
                                        </Link>
                                        <MonitorStatusBadge status={monitor.status} />
                                        {!monitor.is_public && (
                                            <span className="rounded border border-slate-700 bg-slate-950 px-2 py-0.5 font-mono text-[10px] text-slate-400">
                                                非公開
                                            </span>
                                        )}
                                    </div>
                                    <p className="truncate font-mono text-xs text-slate-400">
                                        {monitor.method} {monitor.url}
                                    </p>
                                </div>

                                <div className="flex flex-wrap items-center gap-5 font-mono text-xs">
                                    <div>
                                        <p className="text-slate-500">稼働率</p>
                                        <p className="font-semibold text-emerald-400">
                                            {monitor.metrics.uptime_pct.toFixed(2)}%
                                        </p>
                                    </div>
                                    <div>
                                        <p className="text-slate-500">平均レイテンシ</p>
                                        <p className="font-semibold text-slate-200">
                                            {monitor.metrics.avg_latency_ms}ms
                                        </p>
                                    </div>
                                    <div>
                                        <p className="text-slate-500">最終チェック</p>
                                        <p className="font-medium text-slate-300">
                                            {formatRelativeTime(monitor.last_checked_at)}
                                        </p>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <button
                                            type="button"
                                            onClick={() => router.post(`/monitors/${monitor.id}/toggle`)}
                                            className="rounded-lg border border-slate-700 px-3 py-1.5 text-slate-300 transition hover:bg-slate-800"
                                        >
                                            {monitor.status === 'paused' ? '再開' : '一時停止'}
                                        </button>
                                        <Link
                                            href={`/monitors/${monitor.id}`}
                                            className="rounded-lg bg-slate-800 px-3 py-1.5 text-white transition hover:bg-slate-700"
                                        >
                                            詳細
                                        </Link>
                                    </div>
                                </div>
                            </div>

                            <div className="mt-4">
                                <UptimeBars checks={monitor.recent_checks} slots={24} />
                            </div>
                        </div>
                    ))
                )}
            </div>
        </AppLayout>
    );
}
