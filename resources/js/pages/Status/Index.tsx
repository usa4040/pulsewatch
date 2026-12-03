import { Link } from '@inertiajs/react';
import { IncidentStatusBadge, MonitorStatusBadge, SeverityBadge } from '../../components/StatusBadge';
import { UptimeBars } from '../../components/UptimeBars';
import { PublicLayout } from '../../layouts/PublicLayout';
import type { Incident, MonitorWithSummary, StatusSummary } from '../../types/pulsewatch';
import { formatRelativeTime, formatTimestamp } from '../../types/pulsewatch';

interface StatusIndexProps {
    status: 'operational' | 'degraded' | 'outage';
    updatedAt: string;
    summary: StatusSummary;
    monitors: MonitorWithSummary[];
    incidents: Incident[];
}

const bannerConfig = {
    operational: {
        title: 'All Systems Operational',
        subtitle: 'All monitored endpoints are responding within expected thresholds.',
        wrapper: 'border-emerald-500/30 bg-emerald-500/10',
        dot: 'bg-emerald-400 shadow-[0_0_12px_#10b981]',
        text: 'text-emerald-200',
    },
    degraded: {
        title: 'Partial System Degradation',
        subtitle: 'One or more services are experiencing elevated errors or active investigations.',
        wrapper: 'border-amber-500/30 bg-amber-500/10',
        dot: 'bg-amber-400 shadow-[0_0_12px_#f59e0b]',
        text: 'text-amber-200',
    },
    outage: {
        title: 'Major Service Disruption',
        subtitle: 'Critical endpoints are failing health probes and escalation workflows are active.',
        wrapper: 'border-rose-500/35 bg-rose-500/10',
        dot: 'bg-rose-400 animate-pulse shadow-[0_0_12px_#f43f5e]',
        text: 'text-rose-200',
    },
};

export default function StatusIndex({ status, updatedAt, summary, monitors, incidents }: StatusIndexProps) {
    const banner = bannerConfig[status] ?? bannerConfig.operational;

    return (
        <PublicLayout>
            <section className={`rounded-2xl border p-6 sm:p-8 ${banner.wrapper}`}>
                <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
                    <div className="space-y-1.5">
                        <div className="flex items-center gap-3">
                            <span className={`size-3 rounded-full ${banner.dot}`} />
                            <h1 className={`text-2xl font-semibold tracking-tight ${banner.text}`}>{banner.title}</h1>
                        </div>
                        <p className="text-sm text-slate-300">{banner.subtitle}</p>
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                        <Link
                            href="/login"
                            className="rounded-lg border border-slate-700/80 bg-slate-900/80 px-4 py-2 text-xs font-semibold text-slate-100 transition hover:bg-slate-800"
                        >
                            Launch Demo Console →
                        </Link>
                    </div>
                </div>

                <div className="mt-6 grid grid-cols-2 gap-3 border-t border-white/10 pt-5 sm:grid-cols-4">
                    <div>
                        <p className="text-xs text-slate-400">Public Endpoints</p>
                        <p className="mt-0.5 font-mono text-lg font-semibold text-white">{summary.total}</p>
                    </div>
                    <div>
                        <p className="text-xs text-slate-400">Operational</p>
                        <p className="mt-0.5 font-mono text-lg font-semibold text-emerald-400">{summary.up}</p>
                    </div>
                    <div>
                        <p className="text-xs text-slate-400">Down / Degraded</p>
                        <p className="mt-0.5 font-mono text-lg font-semibold text-rose-400">{summary.down}</p>
                    </div>
                    <div>
                        <p className="text-xs text-slate-400">Last Updated</p>
                        <p className="mt-0.5 font-mono text-sm font-medium text-slate-200">
                            {formatRelativeTime(updatedAt)}
                        </p>
                    </div>
                </div>
            </section>

            <section className="mt-8 space-y-4">
                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-semibold tracking-tight text-white">Monitored Services</h2>
                    <span className="font-mono text-xs text-slate-400">Last 30 probes per endpoint</span>
                </div>

                {monitors.length === 0 ? (
                    <div className="rounded-2xl border border-slate-800 bg-slate-900/50 p-10 text-center text-sm text-slate-400">
                        No public monitors are configured yet.
                    </div>
                ) : (
                    <div className="space-y-3">
                        {monitors.map((monitor) => (
                            <div
                                key={monitor.id}
                                className="rounded-2xl border border-slate-800/90 bg-slate-900/60 p-5 transition hover:border-slate-700"
                            >
                                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                                    <div className="space-y-1">
                                        <div className="flex items-center gap-2.5">
                                            <Link
                                                href={`/status/${monitor.slug}`}
                                                className="text-base font-semibold text-white hover:text-emerald-300"
                                            >
                                                {monitor.name}
                                            </Link>
                                            <MonitorStatusBadge status={monitor.status} />
                                        </div>
                                        <p className="font-mono text-xs text-slate-400">
                                            {monitor.method} {monitor.url}
                                        </p>
                                    </div>

                                    <div className="flex items-center gap-5 font-mono text-xs">
                                        <div className="text-right">
                                            <p className="text-slate-500">Uptime</p>
                                            <p className="font-semibold text-emerald-400">
                                                {monitor.metrics.uptime_pct.toFixed(2)}%
                                            </p>
                                        </div>
                                        <div className="text-right">
                                            <p className="text-slate-500">Avg Latency</p>
                                            <p className="font-semibold text-slate-200">
                                                {monitor.metrics.avg_latency_ms}ms
                                            </p>
                                        </div>
                                        <Link
                                            href={`/status/${monitor.slug}`}
                                            className="rounded-lg border border-slate-700 px-3 py-1.5 text-slate-200 transition hover:bg-slate-800"
                                        >
                                            Details
                                        </Link>
                                    </div>
                                </div>

                                <div className="mt-4">
                                    <UptimeBars checks={monitor.recent_checks} slots={30} />
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </section>

            <section className="mt-10 space-y-4">
                <h2 className="text-lg font-semibold tracking-tight text-white">Recent Incident Timeline</h2>

                {incidents.length === 0 ? (
                    <div className="rounded-2xl border border-slate-800 bg-slate-900/40 p-6 text-sm text-slate-400">
                        No incidents reported across public endpoints.
                    </div>
                ) : (
                    <div className="space-y-3">
                        {incidents.map((incident) => (
                            <div
                                key={incident.id}
                                className="rounded-2xl border border-slate-800/90 bg-slate-900/50 p-5"
                            >
                                <div className="flex flex-wrap items-start justify-between gap-2">
                                    <div className="space-y-1">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <SeverityBadge severity={incident.severity} />
                                            <IncidentStatusBadge status={incident.status} />
                                            <h3 className="text-sm font-semibold text-white">{incident.title}</h3>
                                        </div>
                                        {incident.monitor && (
                                            <p className="text-xs text-slate-400">
                                                Service:{' '}
                                                <Link
                                                    href={`/status/${incident.monitor.slug}`}
                                                    className="text-emerald-400 hover:underline"
                                                >
                                                    {incident.monitor.name}
                                                </Link>
                                            </p>
                                        )}
                                    </div>
                                    <span className="font-mono text-xs text-slate-500">
                                        Started {formatTimestamp(incident.started_at)}
                                    </span>
                                </div>

                                {incident.updates && incident.updates.length > 0 && (
                                    <div className="mt-4 space-y-2 border-l border-slate-800 pl-4">
                                        {incident.updates.map((upd) => (
                                            <div key={upd.id} className="text-xs">
                                                <span className="font-mono uppercase text-slate-400">[{upd.kind}]</span>{' '}
                                                <span className="text-slate-200">{upd.message}</span>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </div>
                        ))}
                    </div>
                )}
            </section>
        </PublicLayout>
    );
}
