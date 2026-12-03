import { Link } from '@inertiajs/react';
import { LatencyChart } from '../../components/LatencyChart';
import { IncidentStatusBadge, MonitorStatusBadge, SeverityBadge } from '../../components/StatusBadge';
import { UptimeBars } from '../../components/UptimeBars';
import { PublicLayout } from '../../layouts/PublicLayout';
import type { CheckResult, Incident, Monitor, MonitorMetrics } from '../../types/pulsewatch';
import { formatRelativeTime, formatTimestamp } from '../../types/pulsewatch';

interface StatusShowProps {
    monitor: Monitor;
    metrics: MonitorMetrics;
    checks: CheckResult[];
    incidents: Incident[];
}

export default function StatusShow({ monitor, metrics, checks, incidents }: StatusShowProps) {
    return (
        <PublicLayout>
            <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
                <div>
                    <Link href="/" className="text-xs font-medium text-slate-400 hover:text-slate-200">
                        ← Back to All Services
                    </Link>
                    <div className="mt-2 flex items-center gap-3">
                        <h1 className="text-2xl font-semibold tracking-tight text-white">{monitor.name}</h1>
                        <MonitorStatusBadge status={monitor.status} />
                    </div>
                    <p className="mt-1 font-mono text-xs text-slate-400">
                        {monitor.method} {monitor.url} · Expect HTTP {monitor.expected_status}
                    </p>
                </div>

                <div className="font-mono text-xs text-slate-400">
                    Last checked {formatRelativeTime(monitor.last_checked_at)}
                </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-4">
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Uptime</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-emerald-400">
                        {metrics.uptime_pct.toFixed(2)}%
                    </p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Average Latency</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-white">{metrics.avg_latency_ms}ms</p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">P95 Latency</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-amber-300">{metrics.p95_latency_ms}ms</p>
                </div>
                <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                    <p className="text-xs text-slate-400">Probe Interval</p>
                    <p className="mt-1 font-mono text-2xl font-semibold text-slate-200">{monitor.interval_seconds}s</p>
                </div>
            </div>

            <div className="mt-6 rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                <h2 className="mb-3 text-sm font-semibold text-white">Availability History (Last 40 Probes)</h2>
                <UptimeBars checks={checks} slots={40} />
            </div>

            <div className="mt-6 rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                <h2 className="mb-4 text-sm font-semibold text-white">Response Latency Telemetry</h2>
                <LatencyChart checks={checks} metrics={metrics} />
            </div>

            <div className="mt-6 space-y-3">
                <h2 className="text-base font-semibold text-white">Service Incidents</h2>
                {incidents.length === 0 ? (
                    <div className="rounded-xl border border-slate-800 bg-slate-900/40 p-5 text-sm text-slate-400">
                        No incidents recorded for this endpoint.
                    </div>
                ) : (
                    incidents.map((incident) => (
                        <div key={incident.id} className="rounded-xl border border-slate-800 bg-slate-900/60 p-5">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div className="flex items-center gap-2">
                                    <SeverityBadge severity={incident.severity} />
                                    <IncidentStatusBadge status={incident.status} />
                                    <span className="text-sm font-medium text-white">{incident.title}</span>
                                </div>
                                <span className="font-mono text-xs text-slate-500">
                                    {formatTimestamp(incident.started_at)}
                                </span>
                            </div>
                        </div>
                    ))
                )}
            </div>
        </PublicLayout>
    );
}
