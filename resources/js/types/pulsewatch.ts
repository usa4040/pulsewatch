export type MonitorStatus = 'pending' | 'up' | 'down' | 'paused';

export type IncidentStatus = 'investigating' | 'acknowledged' | 'resolved';

export type IncidentSeverity = 'degraded' | 'major';

export type UpdateKind = 'opened' | 'acknowledged' | 'escalated' | 'note' | 'resolved';

export interface User {
    id: number;
    name: string;
    email: string;
    created_at: string;
    updated_at: string;
}

export interface CheckResult {
    id: number;
    monitor_id: number;
    status_code: number | null;
    latency_ms: number;
    succeeded: boolean;
    response_bytes: number;
    error_message: string | null;
    checked_at: string;
}

export interface Monitor {
    id: number;
    user_id: number;
    name: string;
    slug: string;
    url: string;
    method: string;
    expected_status: number;
    keyword: string | null;
    interval_seconds: number;
    timeout_seconds: number;
    failure_threshold: number;
    status: MonitorStatus;
    consecutive_failures: number;
    is_public: boolean;
    last_status_code: number | null;
    last_latency_ms: number | null;
    last_error: string | null;
    last_checked_at: string | null;
    next_check_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface MonitorMetrics {
    uptime_pct: number;
    avg_latency_ms: number;
    p50_latency_ms: number;
    p95_latency_ms: number;
    total_checks: number;
}

export interface MonitorWithSummary extends Monitor {
    metrics: MonitorMetrics;
    recent_checks: CheckResult[];
}

export interface IncidentUpdate {
    id: number;
    incident_id: number;
    user_id: number | null;
    kind: UpdateKind;
    message: string;
    created_at: string;
    user?: User | null;
}

export interface Incident {
    id: number;
    monitor_id: number;
    title: string;
    status: IncidentStatus;
    severity: IncidentSeverity;
    started_at: string;
    acknowledged_at: string | null;
    resolved_at: string | null;
    summary: string | null;
    created_at: string;
    updated_at: string;
    monitor?: Monitor;
    updates?: IncidentUpdate[];
    updates_count?: number;
}

export interface StatusSummary {
    total: number;
    up: number;
    down: number;
    paused: number;
    pending: number;
    active_incidents: number;
}

export interface SharedPageProps {
    [key: string]: unknown;
    name: string;
    status?: unknown;
    auth?: {
        user: User | null;
    };
}

export function formatRelativeTime(iso: string | null | undefined): string {
    if (!iso) return 'Never';
    const diffMs = Date.now() - new Date(iso).getTime();
    const diffSec = Math.max(0, Math.floor(diffMs / 1000));
    if (diffSec < 60) return `${diffSec}s ago`;
    const diffMin = Math.floor(diffSec / 60);
    if (diffMin < 60) return `${diffMin}m ago`;
    const diffHr = Math.floor(diffMin / 60);
    if (diffHr < 24) return `${diffHr}h ago`;
    return `${Math.floor(diffHr / 24)}d ago`;
}

export function formatTimestamp(iso: string | null | undefined): string {
    if (!iso) return '—';
    return new Date(iso).toLocaleString('en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
    });
}
