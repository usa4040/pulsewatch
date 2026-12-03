import { Form, Link, router } from '@inertiajs/react';
import { IncidentStatusBadge, SeverityBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { Incident, UpdateKind } from '../../types/pulsewatch';
import { formatTimestamp } from '../../types/pulsewatch';

const updateStyles: Record<UpdateKind, { label: string; style: string }> = {
    opened: { label: '起票', style: 'border-rose-500/40 bg-rose-500/15 text-rose-300' },
    escalated: { label: 'エスカレーション', style: 'border-rose-500/50 bg-rose-500/20 text-rose-200' },
    acknowledged: { label: '確認済み', style: 'border-amber-500/40 bg-amber-500/15 text-amber-300' },
    note: { label: 'メモ', style: 'border-sky-500/40 bg-sky-500/15 text-sky-300' },
    resolved: { label: '解決済み', style: 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300' },
};

export default function IncidentsShow({ incident }: { incident: Incident }) {
    const updates = incident.updates ?? [];

    return (
        <AppLayout>
            <div className="mx-auto max-w-4xl">
                <div className="mb-6">
                    <Link href="/incidents" className="text-xs font-medium text-slate-400 hover:text-slate-200">
                        ← インシデント一覧に戻る
                    </Link>

                    <div className="mt-2 flex flex-col justify-between gap-4 sm:flex-row sm:items-start">
                        <div className="space-y-2">
                            <div className="flex flex-wrap items-center gap-2">
                                <SeverityBadge severity={incident.severity} />
                                <IncidentStatusBadge status={incident.status} />
                                <span className="font-mono text-xs text-slate-500">インシデント #{incident.id}</span>
                            </div>
                            <h1 className="text-2xl font-semibold tracking-tight text-white">{incident.title}</h1>
                            {incident.monitor && (
                                <p className="text-sm text-slate-400">
                                    対象モニター:{' '}
                                    <Link
                                        href={`/monitors/${incident.monitor.id}`}
                                        className="font-medium text-emerald-400 hover:underline"
                                    >
                                        {incident.monitor.name}
                                    </Link>{' '}
                                    <span className="font-mono text-xs text-slate-500">({incident.monitor.url})</span>
                                </p>
                            )}
                        </div>

                        {incident.status !== 'resolved' && (
                            <div className="flex flex-wrap items-center gap-2">
                                {incident.status === 'investigating' && (
                                    <button
                                        type="button"
                                        onClick={() => router.post(`/incidents/${incident.id}/acknowledge`)}
                                        className="rounded-lg border border-amber-500/40 bg-amber-500/15 px-4 py-2 text-xs font-semibold text-amber-200 transition hover:bg-amber-500/25"
                                    >
                                        対応開始（Acknowledge）
                                    </button>
                                )}
                                <button
                                    type="button"
                                    onClick={() => router.post(`/incidents/${incident.id}/resolve`)}
                                    className="rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-slate-950 transition hover:bg-emerald-400"
                                >
                                    解決済みにする
                                </button>
                            </div>
                        )}
                    </div>
                </div>

                <div className="grid gap-4 sm:grid-cols-3">
                    <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                        <p className="text-xs text-slate-400">発生日時</p>
                        <p className="mt-1 font-mono text-xs text-slate-200">{formatTimestamp(incident.started_at)}</p>
                    </div>
                    <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                        <p className="text-xs text-slate-400">確認日時</p>
                        <p className="mt-1 font-mono text-xs text-slate-200">
                            {formatTimestamp(incident.acknowledged_at)}
                        </p>
                    </div>
                    <div className="rounded-xl border border-slate-800 bg-slate-900/60 p-4">
                        <p className="text-xs text-slate-400">解決日時</p>
                        <p className="mt-1 font-mono text-xs text-slate-200">{formatTimestamp(incident.resolved_at)}</p>
                    </div>
                </div>

                <div className="mt-6 rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                    <h2 className="mb-5 text-sm font-semibold text-white">インシデントタイムライン</h2>

                    {updates.length === 0 ? (
                        <p className="text-sm text-slate-400">タイムラインの記録はまだありません。</p>
                    ) : (
                        <ol className="space-y-5 border-l border-slate-800 pl-5">
                            {updates.map((upd) => {
                                const badge = updateStyles[upd.kind] ?? updateStyles.note;
                                return (
                                    <li key={upd.id} className="relative">
                                        <span className="absolute -left-[25px] top-1 size-2.5 rounded-full border-2 border-slate-950 bg-slate-400" />
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span
                                                className={`rounded border px-2 py-0.5 font-mono text-[10px] font-semibold ${badge.style}`}
                                            >
                                                {badge.label}
                                            </span>
                                            <span className="font-mono text-xs text-slate-500">
                                                {formatTimestamp(upd.created_at)}
                                            </span>
                                            {upd.user && (
                                                <span className="text-xs text-slate-400">担当: {upd.user.name}</span>
                                            )}
                                        </div>
                                        <p className="mt-1.5 text-sm text-slate-200">{upd.message}</p>
                                    </li>
                                );
                            })}
                        </ol>
                    )}

                    <div className="mt-6 border-t border-slate-800 pt-5">
                        <h3 className="mb-3 text-xs font-semibold uppercase tracking-wider text-slate-400">
                            タイムラインに追記
                        </h3>
                        <Form
                            action={`/incidents/${incident.id}/updates`}
                            method="post"
                            resetOnSuccess
                            className="space-y-3"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <textarea
                                        name="message"
                                        rows={3}
                                        placeholder="原因調査の結果や暫定対処、引き継ぎメモなどを記録..."
                                        className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none"
                                        required
                                    />
                                    {errors.message && <p className="text-xs text-rose-400">{errors.message}</p>}
                                    <div className="flex justify-end">
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-slate-100 px-4 py-2 text-xs font-semibold text-slate-950 transition hover:bg-white disabled:opacity-60"
                                        >
                                            {processing ? '送信中...' : '追記する'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
