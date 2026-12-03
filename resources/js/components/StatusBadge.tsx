import type { IncidentSeverity, IncidentStatus, MonitorStatus } from '../types/pulsewatch';

const monitorStyles: Record<MonitorStatus, { label: string; dot: string; badge: string }> = {
    up: {
        label: '稼働中',
        dot: 'bg-emerald-400',
        badge: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300',
    },
    down: {
        label: '障害発生',
        dot: 'bg-rose-400 animate-pulse',
        badge: 'border-rose-500/30 bg-rose-500/10 text-rose-300',
    },
    paused: {
        label: '一時停止',
        dot: 'bg-slate-400',
        badge: 'border-slate-700 bg-slate-800/80 text-slate-300',
    },
    pending: {
        label: '待機中',
        dot: 'bg-amber-400',
        badge: 'border-amber-500/30 bg-amber-500/10 text-amber-300',
    },
};

const incidentStatusStyles: Record<IncidentStatus, { label: string; badge: string }> = {
    investigating: {
        label: '調査中',
        badge: 'border-rose-500/30 bg-rose-500/10 text-rose-300',
    },
    acknowledged: {
        label: '対応中',
        badge: 'border-amber-500/30 bg-amber-500/10 text-amber-300',
    },
    resolved: {
        label: '解決済み',
        badge: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300',
    },
};

const severityStyles: Record<IncidentSeverity, { label: string; badge: string }> = {
    major: {
        label: '重大',
        badge: 'border-rose-500/40 bg-rose-500/15 text-rose-200',
    },
    degraded: {
        label: '軽微',
        badge: 'border-amber-500/40 bg-amber-500/15 text-amber-200',
    },
};

export function MonitorStatusBadge({ status }: { status: MonitorStatus }) {
    const cfg = monitorStyles[status] ?? monitorStyles.pending;
    return (
        <span
            className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium ${cfg.badge}`}
        >
            <span className={`size-1.5 rounded-full ${cfg.dot}`} />
            {cfg.label}
        </span>
    );
}

export function IncidentStatusBadge({ status }: { status: IncidentStatus }) {
    const cfg = incidentStatusStyles[status] ?? incidentStatusStyles.investigating;
    return (
        <span className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${cfg.badge}`}>
            {cfg.label}
        </span>
    );
}

export function SeverityBadge({ severity }: { severity: IncidentSeverity }) {
    const cfg = severityStyles[severity] ?? severityStyles.degraded;
    return (
        <span
            className={`inline-flex items-center rounded border px-2 py-0.5 text-[11px] font-semibold tracking-wider ${cfg.badge}`}
        >
            {cfg.label}
        </span>
    );
}
