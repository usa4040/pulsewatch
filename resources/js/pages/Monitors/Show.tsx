import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { LatencyChart } from '../../components/LatencyChart';
import { IncidentStatusBadge, MonitorStatusBadge, SeverityBadge } from '../../components/StatusBadge';
import { UptimeBars } from '../../components/UptimeBars';
import { AppLayout } from '../../layouts/AppLayout';
import type { CheckResult, Incident, Monitor, MonitorMetrics } from '../../types/pulsewatch';
import { formatRelativeTime, formatTimestamp } from '../../types/pulsewatch';

interface MonitorsShowProps {
    monitor: Monitor;
    metrics: MonitorMetrics;
    checks: CheckResult[];
    incidents: Incident[];
}

export default function MonitorsShow({ monitor, metrics, checks, incidents }: MonitorsShowProps) {
    const [probing, setProbing] = useState(false);

    function runProbe() {
        setProbing(true);
        router.post(
            `/monitors/${monitor.id}/checks`,
            {},
            {
                onFinish: () => setProbing(false),
            },
        );
    }

    function deleteMonitor() {
        if (window.confirm(`Delete monitor "${monitor.name}" and all check history?`)) {
            router.delete(`/monitors/${monitor.id}`);
        }
    }

    return (
        <AppLayout>
            <div className="flex flex-col justify-between gap-4 lg:flex-row lg:items-start">
                <div>
                    <Link href="/dashboard" className="text-xs font-medium text-slate-400 hover:text-slate-200">
                        ← Back to Monitors
                    </Link>
                    <div className="mt-2 flex flex-wrap items-center gap-3">
                        <h1 className="text-2xl font-semibold tracking-tight text-white">{monitor.name}</h1>
                        <MonitorStatusBadge status={monitor.status} />
                        {monitor.is_public && (
                            <Link
                                href={`/status/${monitor.slug}`}
                                className="rounded-md border border-slate-700 bg-slate-900 px-2.5 py-0.5 font-mono text-xs text-emerald-400 hover:bg-slate-800"
                            >
                                Public Page ↗
                            </Link>
                        )}
                    </div>
                    <p className="mt-1 font-mono text-xs text-slate-400">
                        {monitor.method} {monitor.url} · Expect HTTP {monitor.expected_status}
                        {monitor.keyword ? ` · Keyword "${monitor.keyword}"` : ''}
                    </p>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <button
                        type="button"
                        onClick={runProbe}
                        disabled={probing}
                        className="rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-slate-950 transition hover:bg-emerald-400 disabled:opacity-60"
                    >
                        {probing ? 'Probing...' : 'Run Check Now'}
                    </button>
                    <button
                        type="button"
                        onClick={() => router.post(`/monitors/${monitor.id}/toggle`)}
                        className="rounded-lg border border-slate-700 bg-slate-900 px-3.5 py-2 text-xs font-medium text-slate-200 transition hover:bg-slate-800"
                    >
                        {monitor.status === 'paused' ? 'Resume' : 'Pause'}
                    </button>
                    <Link
                        href={`/monitors/${monitor.id}/edit`}
                        className="rounded-lg border border-slate-700 px-3.5 py-2 text-xs font-medium text-slate-200 transition hover:bg-slate-800"
                    >
                        Edit
                    </Link>
                    <button
                        type="button"
                        onClick={deleteMonitor}
                        className="rounded-lg border border-rose-500/40 bg-rose-500/10 px-3.5 py-2 text-xs font-medium text-rose-300 transition hover:bg-rose-500/20"
                    >
                        Delete
                    </button>
                </div>
            </div>

            <div className="mt-6 grid gap-4 sm:grid-cols-4">
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Uptime (Last {metrics.total_checks})</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-emerald-400">
                        {metrics.uptime_pct.toFixed(2)}%
                    </p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Avg / P95 Latency</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-white">
                        {metrics.avg_latency_ms}ms{' '}
                        <span className="text-sm font-normal text-amber-300">/ {metrics.p95_latency_ms}ms</span>
                    </p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Last Check</p>
                    <p className="mt-1 font-mono text-xl font-semibold text-slate-200">
                        {formatRelativeTime(monitor.last_checked_at)}
                    </p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Interval / Threshold</p>
                    <p className="mt-1 font-mono text-xl font-semibold text-slate-200">
                        {monitor.interval_seconds}s / {monitor.failure_threshold}x
                    </p>
                </div>
            </div>

            <div className="mt-6 rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                <h2 className="mb-3 text-sm font-semibold text-white">Availability History (Last 40 Probes)</h2>
                <UptimeBars checks={checks} slots={40} />
            </div>

            <div className="mt-6 rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                <h2 className="mb-4 text-sm font-semibold text-white">Latency Distribution</h2>
                <LatencyChart checks={checks} metrics={metrics} />
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-2">
                <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                    <h2 className="mb-4 text-sm font-semibold text-white">Recent Check Log</h2>
                    {checks.length === 0 ? (
                        <p className="text-sm text-slate-400">No check results recorded yet.</p>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="w-full text-left font-mono text-xs">
                                <thead className="border-b border-slate-800 text-slate-500">
                                    <tr>
                                        <th className="pb-2">Time</th>
                                        <th className="pb-2">Status</th>
                                        <th className="pb-2">Latency</th>
                                        <th className="pb-2">Result</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-800/70">
                                    {[...checks]
                                        .reverse()
                                        .slice(0, 12)
                                        .map((check) => (
                                            <tr key={check.id} className="text-slate-300">
                                                <td className="py-2 pr-3 whitespace-nowrap text-slate-400">
                                                    {formatTimestamp(check.checked_at)}
                                                </td>
                                                <td className="py-2 pr-3">
                                                    <span
                                                        className={
                                                            check.succeeded ? 'text-emerald-400' : 'text-rose-400'
                                                        }
                                                    >
                                                        {check.status_code ?? 'ERR'}
                                                    </span>
                                                </td>
                                                <td className="py-2 pr-3">{check.latency_ms}ms</td>
                                                <td className="py-2 truncate max-w-48">
                                                    {check.succeeded ? (
                                                        <span className="text-emerald-400">
                                                            OK ({check.response_bytes}B)
                                                        </span>
                                                    ) : (
                                                        <span className="text-rose-300">
                                                            {check.error_message ?? 'Failed'}
                                                        </span>
                                                    )}
                                                </td>
                                            </tr>
                                        ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </div>

                <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                    <h2 className="mb-4 text-sm font-semibold text-white">Incidents</h2>
                    {incidents.length === 0 ? (
                        <p className="text-sm text-slate-400">Zero incidents for this monitor.</p>
                    ) : (
                        <div className="space-y-3">
                            {incidents.map((incident) => (
                                <Link
                                    key={incident.id}
                                    href={`/incidents/${incident.id}`}
                                    className="block rounded-xl border border-slate-800 bg-slate-950/60 p-4 transition hover:border-slate-700"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <div className="flex items-center gap-2">
                                            <SeverityBadge severity={incident.severity} />
                                            <IncidentStatusBadge status={incident.status} />
                                        </div>
                                        <span className="font-mono text-xs text-slate-500">
                                            {formatRelativeTime(incident.started_at)}
                                        </span>
                                    </div>
                                    <p className="mt-2 text-sm font-medium text-white">{incident.title}</p>
                                </Link>
                            ))}
                        </div>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
