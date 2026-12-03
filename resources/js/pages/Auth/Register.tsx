import { Form, Link } from '@inertiajs/react';
import { PublicLayout } from '../../layouts/PublicLayout';

export default function Register() {
    return (
        <PublicLayout>
            <div className="mx-auto max-w-md py-8">
                <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-6 sm:p-8">
                    <div className="mb-6">
                        <h1 className="text-xl font-semibold text-white">Create your PulseWatch account</h1>
                        <p className="mt-1 text-sm text-slate-400">
                            Start monitoring HTTP services with durable escalation workflows.
                        </p>
                    </div>

                    <Form action="/register" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label htmlFor="name" className="block text-sm font-medium text-slate-200">
                                        Name
                                    </label>
                                    <input
                                        id="name"
                                        name="name"
                                        type="text"
                                        autoComplete="name"
                                        className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                        required
                                    />
                                    {errors.name && <p className="mt-1.5 text-xs text-rose-400">{errors.name}</p>}
                                </div>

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
                                        autoComplete="new-password"
                                        className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                        required
                                    />
                                    {errors.password && (
                                        <p className="mt-1.5 text-xs text-rose-400">{errors.password}</p>
                                    )}
                                </div>

                                <div>
                                    <label
                                        htmlFor="password_confirmation"
                                        className="block text-sm font-medium text-slate-200"
                                    >
                                        Confirm Password
                                    </label>
                                    <input
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        type="password"
                                        autoComplete="new-password"
                                        className="mt-1.5 w-full rounded-lg border border-slate-700 bg-slate-950 px-3.5 py-2.5 text-sm text-slate-100 focus:border-emerald-500 focus:outline-none"
                                        required
                                    />
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-lg bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-slate-950 transition hover:bg-emerald-400 disabled:opacity-60"
                                >
                                    {processing ? 'Creating account...' : 'Create Account'}
                                </button>
                            </>
                        )}
                    </Form>

                    <p className="mt-5 text-center text-xs text-slate-400">
                        Already have an account?{' '}
                        <Link href="/login" className="font-medium text-emerald-400 hover:underline">
                            Sign in
                        </Link>
                    </p>
                </div>
            </div>
        </PublicLayout>
    );
}
