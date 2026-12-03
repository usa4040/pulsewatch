import { Form, Link, router } from '@inertiajs/react';
import { PublicLayout } from '../../layouts/PublicLayout';

export default function Login() {
    return (
        <PublicLayout>
            <div className="mx-auto max-w-md py-8">
                <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-6 sm:p-8">
                    <div className="mb-6">
                        <h1 className="text-xl font-semibold text-white">Sign in to PulseWatch</h1>
                        <p className="mt-1 text-sm text-slate-400">
                            Manage uptime monitors, run concurrent probes, and handle incident workflows.
                        </p>
                    </div>

                    <div className="mb-6 rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-4">
                        <div className="flex items-center justify-between gap-3">
                            <div>
                                <p className="text-xs font-semibold uppercase tracking-wider text-emerald-300">
                                    Instant Portfolio Demo
                                </p>
                                <p className="mt-0.5 font-mono text-xs text-slate-300">
                                    demo@pulsewatch.dev / password
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => router.post('/demo-login')}
                                className="shrink-0 rounded-lg bg-emerald-500 px-3.5 py-2 text-xs font-semibold text-slate-950 transition hover:bg-emerald-400"
                            >
                                Try Demo Account
                            </button>
                        </div>
                    </div>

                    <Form action="/login" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label htmlFor="email" className="block text-sm font-medium text-slate-200">
                                        Email address
                                    </label>
                                    <input
                                        id="email"
                                        name="email"
                                        type="email"
                                        autoComplete="email"
                                        className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                        required
                                    />
                                    {errors.email && <p className="mt-1.5 text-xs text-rose-400">{errors.email}</p>}
                                </div>

                                <div>
                                    <label htmlFor="password" className="block text-sm font-medium text-slate-200">
                                        Password
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                        required
                                    />
                                    {errors.password && (
                                        <p className="mt-1.5 text-xs text-rose-400">{errors.password}</p>
                                    )}
                                </div>

                                <label className="flex items-center gap-2 text-xs text-slate-300">
                                    <input
                                        type="checkbox"
                                        name="remember"
                                        value="true"
                                        className="size-4 rounded border-slate-700 bg-slate-950 text-emerald-500"
                                    />
                                    <span>Keep me signed in</span>
                                </label>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-lg bg-slate-100 px-4 py-2.5 text-sm font-semibold text-slate-950 transition hover:bg-white disabled:opacity-60"
                                >
                                    {processing ? 'Signing in...' : 'Sign In'}
                                </button>
                            </>
                        )}
                    </Form>

                    <p className="mt-5 text-center text-xs text-slate-400">
                        Need an account?{' '}
                        <Link href="/register" className="font-medium text-emerald-400 hover:underline">
                            Create one
                        </Link>
                    </p>
                </div>
            </div>
        </PublicLayout>
    );
}
