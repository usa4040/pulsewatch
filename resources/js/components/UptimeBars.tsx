import { useState } from 'react';
import type { CheckResult } from '../types/pulsewatch';
import { formatTimestamp } from '../types/pulsewatch';

interface UptimeBarsProps {
    checks: CheckResult[];
    slots?: number;
}

export function UptimeBars({ checks, slots = 30 }: UptimeBarsProps) {
    const [hovered, setHovered] = useState<CheckResult | null>(null);

    const padded: (CheckResult | null)[] = [];
    const slice = checks.slice(-slots);
    const emptyCount = Math.max(0, slots - slice.length);
    for (let i = 0; i < emptyCount; i++) {
        padded.push(null);
    }
    for (const c of slice) {
        padded.push(c);
    }

    return (
        <div className="space-y-1.5">
            <div className="flex h-7 items-stretch gap-1" onMouseLeave={() => setHovered(null)}>
                {padded.map((check, idx) => {
                    if (!check) {
                        return <div key={`empty-${idx}`} className="flex-1 rounded-xs bg-slate-800/70" />;
                    }
                    const color = check.succeeded
                        ? 'bg-emerald-500/85 hover:bg-emerald-400'
                        : 'bg-rose-500/90 hover:bg-rose-400';
                    return (
                        <button
                            key={check.id}
                            type="button"
                            onMouseEnter={() => setHovered(check)}
                            onFocus={() => setHovered(check)}
                            aria-label={`チェック${check.succeeded ? '成功' : '失敗'} (${check.latency_ms}ms)`}
                            className={`flex-1 rounded-xs transition-transform hover:scale-y-110 focus:outline-none ${color}`}
                        />
                    );
                })}
            </div>
            <div className="flex min-h-4 items-center justify-between font-mono text-[11px] text-slate-400">
                {hovered ? (
                    <span className="truncate text-slate-200">
                        {formatTimestamp(hovered.checked_at)} ·{' '}
                        <span className={hovered.succeeded ? 'text-emerald-400' : 'text-rose-400'}>
                            {hovered.status_code ?? 'ERR'}
                        </span>{' '}
                        · {hovered.latency_ms}ms
                        {hovered.error_message ? ` · ${hovered.error_message}` : ''}
                    </span>
                ) : (
                    <>
                        <span>
                            {checks.length > 0
                                ? `直近 ${Math.min(checks.length, slots)} 回のプローブ`
                                : 'プローブ未実行'}
                        </span>
                        <span>現在</span>
                    </>
                )}
            </div>
        </div>
    );
}
