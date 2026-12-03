import type { IncidentSeverity, IncidentStatus, MonitorStatus } from '../types/pulsewatch';

const monitorStyles: Record<MonitorStatus, { label: string; dot: string; badge: string }> = {
    up: {
        label: 'Operational',
        dot: 'bg-emerald-400',
        badge: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300',
    },
    down: {
        label: 'Down',
        dot: 'bg-rose-400 animate-pulse',
        badge: 'border-rose-500/30 bg-rose-500/10 text-rose-300',
    },
    paused: {
        label: 'Paused',
        dot: 'bg-slate-400',
        badge: 'border-slate-700 bg-slate-800/80 text-slate-300',
    },
    pending: {
        label: 'Pending',
        dot: 'bg-amber-400',
        badge: 'border-amber-500/30 bg-amber-500/10 text-amber-300',
    },
};

const incidentStatusStyles: Record<IncidentStatus, string> = {
    investigating: 'border-rose-500/30 bg-rose-500/10 text-rose-300',
    acknowledged: 'border-amber-500/30 bg-amber-500/10 text-amber-300',
    resolved: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300',
};

const severityStyles: Record<IncidentSeverity, string> = {
    major: 'border-rose-500/40 bg-rose-500/15 text-rose-200',
    degraded: 'border-amber-500/40 bg-amber-500/15 text-amber-200',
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
    const style = incidentStatusStyles[status] ?? incidentStatusStyles.investigating;
    return (
        <span
            className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium capitalize ${style}`}
        >
            {status}
        </span>
    );
}

export function SeverityBadge({ severity }: { severity: IncidentSeverity }) {
    const style = severityStyles[severity] ?? severityStyles.degraded;
    return (
        <span
            className={`inline-flex items-center rounded border px-2 py-0.5 font-mono text-[11px] font-semibold uppercase tracking-wider ${style}`}
        >
            {severity}
        </span>
    );
}
