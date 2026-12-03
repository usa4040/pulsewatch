import { Form, Link } from '@inertiajs/react';
import type { Monitor } from '../types/pulsewatch';

interface MonitorFormProps {
    action: string;
    method: 'post' | 'put';
    submitLabel: string;
    cancelHref: string;
    monitor?: Monitor;
}

export function MonitorForm({ action, method, submitLabel, cancelHref, monitor }: MonitorFormProps) {
    return (
        <Form action={action} method={method} className="space-y-6">
            {({ errors, processing }) => (
                <>
                    <div className="grid gap-5 sm:grid-cols-2">
                        <div className="sm:col-span-2">
                            <label htmlFor="name" className="block text-sm font-medium text-slate-200">
                                Monitor Name
                            </label>
                            <input
                                id="name"
                                name="name"
                                type="text"
                                defaultValue={monitor?.name ?? ''}
                                placeholder="e.g. Production Checkout API"
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none"
                                required
                            />
                            {errors.name && <p className="mt-1.5 text-xs text-rose-400">{errors.name}</p>}
                        </div>

                        <div className="sm:col-span-2">
                            <label htmlFor="url" className="block text-sm font-medium text-slate-200">
                                Target URL
                            </label>
                            <input
                                id="url"
                                name="url"
                                type="url"
                                defaultValue={monitor?.url ?? ''}
                                placeholder="https://api.example.com/health"
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none"
                                required
                            />
                            {errors.url && <p className="mt-1.5 text-xs text-rose-400">{errors.url}</p>}
                        </div>

                        <div>
                            <label htmlFor="method" className="block text-sm font-medium text-slate-200">
                                HTTP Method
                            </label>
                            <select
                                id="method"
                                name="method"
                                defaultValue={monitor?.method ?? 'GET'}
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                            >
                                <option value="GET">GET</option>
                                <option value="HEAD">HEAD</option>
                                <option value="POST">POST</option>
                            </select>
                            {errors.method && <p className="mt-1.5 text-xs text-rose-400">{errors.method}</p>}
                        </div>

                        <div>
                            <label htmlFor="expected_status" className="block text-sm font-medium text-slate-200">
                                Expected HTTP Status
                            </label>
                            <input
                                id="expected_status"
                                name="expected_status"
                                type="number"
                                min={100}
                                max={599}
                                defaultValue={monitor?.expected_status ?? 200}
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                required
                            />
                            {errors.expected_status && (
                                <p className="mt-1.5 text-xs text-rose-400">{errors.expected_status}</p>
                            )}
                        </div>

                        <div className="sm:col-span-2">
                            <label htmlFor="keyword" className="block text-sm font-medium text-slate-200">
                                Response Body Keyword <span className="text-slate-500">(optional)</span>
                            </label>
                            <input
                                id="keyword"
                                name="keyword"
                                type="text"
                                defaultValue={monitor?.keyword ?? ''}
                                placeholder="e.g. ok"
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none"
                            />
                            <p className="mt-1 text-xs text-slate-500">
                                Probe fails if the response body does not contain this substring.
                            </p>
                            {errors.keyword && <p className="mt-1.5 text-xs text-rose-400">{errors.keyword}</p>}
                        </div>

                        <div>
                            <label htmlFor="interval_seconds" className="block text-sm font-medium text-slate-200">
                                Check Interval (seconds)
                            </label>
                            <input
                                id="interval_seconds"
                                name="interval_seconds"
                                type="number"
                                min={30}
                                max={3600}
                                defaultValue={monitor?.interval_seconds ?? 60}
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                required
                            />
                            {errors.interval_seconds && (
                                <p className="mt-1.5 text-xs text-rose-400">{errors.interval_seconds}</p>
                            )}
                        </div>

                        <div>
                            <label htmlFor="timeout_seconds" className="block text-sm font-medium text-slate-200">
                                Timeout (seconds)
                            </label>
                            <input
                                id="timeout_seconds"
                                name="timeout_seconds"
                                type="number"
                                min={1}
                                max={30}
                                defaultValue={monitor?.timeout_seconds ?? 10}
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                required
                            />
                            {errors.timeout_seconds && (
                                <p className="mt-1.5 text-xs text-rose-400">{errors.timeout_seconds}</p>
                            )}
                        </div>

                        <div>
                            <label htmlFor="failure_threshold" className="block text-sm font-medium text-slate-200">
                                Failure Threshold
                            </label>
                            <input
                                id="failure_threshold"
                                name="failure_threshold"
                                type="number"
                                min={1}
                                max={10}
                                defaultValue={monitor?.failure_threshold ?? 2}
                                className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 font-mono text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                required
                            />
                            <p className="mt-1 text-xs text-slate-500">
                                Consecutive failures before opening an incident.
                            </p>
                            {errors.failure_threshold && (
                                <p className="mt-1.5 text-xs text-rose-400">{errors.failure_threshold}</p>
                            )}
                        </div>

                        <div className="flex items-center pt-5">
                            <label className="inline-flex cursor-pointer items-center gap-3 text-sm text-slate-200">
                                <input
                                    type="checkbox"
                                    name="is_public"
                                    value="true"
                                    defaultChecked={monitor ? monitor.is_public : true}
                                    className="size-4 rounded border-slate-700 bg-slate-950 text-emerald-500 focus:ring-emerald-500"
                                />
                                <span>Expose on Public Status Page</span>
                            </label>
                        </div>
                    </div>

                    <div className="flex items-center justify-end gap-3 border-t border-slate-800 pt-5">
                        <Link
                            href={cancelHref}
                            className="rounded-lg border border-slate-700 px-4 py-2 text-sm font-medium text-slate-300 transition hover:bg-slate-800"
                        >
                            Cancel
                        </Link>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-lg bg-emerald-500 px-5 py-2 text-sm font-semibold text-slate-950 transition hover:bg-emerald-400 disabled:opacity-60"
                        >
                            {processing ? 'Saving...' : submitLabel}
                        </button>
                    </div>
                </>
            )}
        </Form>
    );
}
