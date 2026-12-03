import { useState } from 'react';
import type { CheckResult, MonitorMetrics } from '../types/pulsewatch';
import { formatTimestamp } from '../types/pulsewatch';

interface LatencyChartProps {
    checks: CheckResult[];
    metrics: MonitorMetrics;
}

export function LatencyChart({ checks, metrics }: LatencyChartProps) {
    const [activeIdx, setActiveIdx] = useState<number | null>(null);

    const width = 720;
    const height = 210;
    const padLeft = 44;
    const padRight = 14;
    const padTop = 18;
    const padBottom = 26;
    const plotWidth = width - padLeft - padRight;
    const plotHeight = height - padTop - padBottom;

    if (checks.length === 0) {
        return (
            <div className="flex h-56 items-center justify-center rounded-xl border border-dashed border-slate-800 bg-slate-950/50 text-sm text-slate-400">
                Run a probe to collect latency telemetry.
            </div>
        );
    }

    const maxLatency = Math.max(50, ...checks.map((c) => c.latency_ms)) * 1.15;
    const points = checks.map((c, idx) => {
        const x = checks.length === 1 ? padLeft + plotWidth / 2 : padLeft + (idx / (checks.length - 1)) * plotWidth;
        const y = padTop + plotHeight - (c.latency_ms / maxLatency) * plotHeight;
        return { x, y, check: c };
    });

    const linePath = points.map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join(' ');
    const areaPath = `${linePath} L ${points[points.length - 1].x.toFixed(1)} ${(padTop + plotHeight).toFixed(1)} L ${points[0].x.toFixed(1)} ${(padTop + plotHeight).toFixed(1)} Z`;

    const yTicks = [0, 0.5, 1].map((ratio) => ({
        value: Math.round(maxLatency * (1 - ratio)),
        y: padTop + ratio * plotHeight,
    }));

    const active = activeIdx !== null ? points[activeIdx] : null;

    return (
        <div className="space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-center gap-2 font-mono text-xs">
                    <span className="rounded-md border border-slate-800 bg-slate-950 px-2.5 py-1 text-slate-300">
                        AVG <span className="text-emerald-400">{metrics.avg_latency_ms}ms</span>
                    </span>
                    <span className="rounded-md border border-slate-800 bg-slate-950 px-2.5 py-1 text-slate-300">
                        P50 <span className="text-sky-400">{metrics.p50_latency_ms}ms</span>
                    </span>
                    <span className="rounded-md border border-slate-800 bg-slate-950 px-2.5 py-1 text-slate-300">
                        P95 <span className="text-amber-400">{metrics.p95_latency_ms}ms</span>
                    </span>
                </div>
                <div className="font-mono text-xs text-slate-400">
                    {active ? (
                        <span className="text-slate-200">
                            {formatTimestamp(active.check.checked_at)} ·{' '}
                            <span className={active.check.succeeded ? 'text-emerald-400' : 'text-rose-400'}>
                                HTTP {active.check.status_code ?? 'ERR'}
                            </span>{' '}
                            · {active.check.latency_ms}ms
                        </span>
                    ) : (
                        <span>Last {checks.length} probes</span>
                    )}
                </div>
            </div>

            <div className="overflow-hidden rounded-xl border border-slate-800/80 bg-slate-950/60 p-2">
                <svg
                    viewBox={`0 0 ${width} ${height}`}
                    className="h-52 w-full select-none"
                    onMouseLeave={() => setActiveIdx(null)}
                >
                    <defs>
                        <linearGradient id="latencyGrad" x1="0" y1="0" x2="0" y2="1">
                            <stop offset="0%" stopColor="#10b981" stopOpacity="0.32" />
                            <stop offset="100%" stopColor="#10b981" stopOpacity="0.02" />
                        </linearGradient>
                    </defs>

                    {yTicks.map((tick) => (
                        <g key={tick.value}>
                            <line
                                x1={padLeft}
                                y1={tick.y}
                                x2={width - padRight}
                                y2={tick.y}
                                stroke="#1e293b"
                                strokeDasharray="3 3"
                            />
                            <text
                                x={padLeft - 8}
                                y={tick.y + 4}
                                textAnchor="end"
                                className="fill-slate-500 font-mono text-[10px]"
                            >
                                {tick.value}ms
                            </text>
                        </g>
                    ))}

                    <path d={areaPath} fill="url(#latencyGrad)" />
                    <path d={linePath} fill="none" stroke="#10b981" strokeWidth="2.2" strokeLinejoin="round" />

                    {points.map((pt, idx) => (
                        <g key={pt.check.id}>
                            <circle
                                cx={pt.x}
                                cy={pt.y}
                                r={activeIdx === idx ? 5 : pt.check.succeeded ? 3 : 4}
                                fill={pt.check.succeeded ? '#34d399' : '#f43f5e'}
                                stroke="#020617"
                                strokeWidth="1.5"
                            />
                            <circle
                                cx={pt.x}
                                cy={pt.y}
                                r={14}
                                fill="transparent"
                                className="cursor-pointer"
                                onMouseEnter={() => setActiveIdx(idx)}
                            />
                        </g>
                    ))}
                </svg>
            </div>
        </div>
    );
}
