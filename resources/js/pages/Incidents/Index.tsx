import { Link, router } from '@inertiajs/react';
import { IncidentStatusBadge, SeverityBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { Incident } from '../../types/pulsewatch';
import { formatRelativeTime, formatTimestamp } from '../../types/pulsewatch';

interface IncidentsIndexProps {
    incidents: Incident[];
    filters: {
        status: string;
    };
}

const tabs = [
    { key: 'all', label: 'すべて' },
    { key: 'open', label: '対応中' },
    { key: 'resolved', label: '解決済み' },
] as const;

export default function IncidentsIndex({ incidents, filters }: IncidentsIndexProps) {
    const activeTab = filters.status || 'all';

    function setTab(next: string) {
        router.get('/incidents', { status: next !== 'all' ? next : undefined }, { preserveState: true, replace: true });
    }

    return (
        <AppLayout>
            <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">インシデント一覧</h1>
                    <p className="mt-1 text-sm text-slate-400">
                        自動検知された障害、15分Durableエスカレーションワークフロー、対応タイムラインを管理します。
                    </p>
                </div>

                <div className="flex items-center gap-1 rounded-xl border border-slate-800 bg-slate-900/60 p-1">
                    {tabs.map((tab) => (
                        <button
                            key={tab.key}
                            type="button"
                            onClick={() => setTab(tab.key)}
                            className={`rounded-lg px-3.5 py-1.5 text-xs font-medium transition ${
                                activeTab === tab.key
                                    ? 'bg-slate-800 text-white'
                                    : 'text-slate-400 hover:text-slate-200'
                            }`}
                        >
                            {tab.label}
                        </button>
                    ))}
                </div>
            </div>

            <div className="mt-6 space-y-3">
                {incidents.length === 0 ? (
                    <div className="rounded-2xl border border-slate-800 bg-slate-900/40 p-10 text-center text-sm text-slate-400">
                        該当するインシデントはありません。
                    </div>
                ) : (
                    incidents.map((incident) => (
                        <Link
                            key={incident.id}
                            href={`/incidents/${incident.id}`}
                            className="block rounded-2xl border border-slate-800/90 bg-slate-900/60 p-5 transition hover:border-slate-700"
                        >
                            <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                                <div className="space-y-1.5">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <SeverityBadge severity={incident.severity} />
                                        <IncidentStatusBadge status={incident.status} />
                                        <h2 className="text-base font-semibold text-white">{incident.title}</h2>
                                    </div>
                                    <p className="text-xs text-slate-400">
                                        モニター:{' '}
                                        <span className="font-medium text-slate-200">
                                            {incident.monitor?.name ?? `#${incident.monitor_id}`}
                                        </span>
                                        {incident.updates_count !== undefined &&
                                            ` · タイムライン ${incident.updates_count} 件`}
                                    </p>
                                </div>

                                <div className="text-right font-mono text-xs text-slate-400">
                                    <p>発生: {formatRelativeTime(incident.started_at)}</p>
                                    <p className="mt-0.5 text-slate-500">{formatTimestamp(incident.started_at)}</p>
                                </div>
                            </div>
                        </Link>
                    ))
                )}
            </div>
        </AppLayout>
    );
}
