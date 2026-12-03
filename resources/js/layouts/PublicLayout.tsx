import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { SharedPageProps } from '../types/pulsewatch';

export function PublicLayout({ children }: { children: ReactNode }) {
    const { auth } = usePage<SharedPageProps>().props;
    const user = auth?.user;

    return (
        <div className="min-h-screen bg-slate-950 text-slate-100">
            <header className="border-b border-slate-800/80 bg-slate-950/90 backdrop-blur">
                <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4 sm:px-6">
                    <Link href="/" className="flex items-center gap-2.5 text-slate-100">
                        <span className="flex size-8 items-center justify-center rounded-lg bg-emerald-500/15 ring-1 ring-emerald-500/40">
                            <span className="size-2.5 rounded-full bg-emerald-400 shadow-[0_0_10px_#10b981]" />
                        </span>
                        <span className="text-base font-semibold tracking-tight">PulseWatch</span>
                        <span className="hidden rounded border border-slate-800 bg-slate-900 px-1.5 py-0.5 font-mono text-[10px] text-slate-400 sm:inline">
                            Laravel Go
                        </span>
                    </Link>

                    <nav className="flex items-center gap-3 text-sm">
                        <Link href="/" className="text-slate-300 transition hover:text-white">
                            Status
                        </Link>
                        <a
                            href="/api/v1/status"
                            target="_blank"
                            rel="noreferrer"
                            className="hidden font-mono text-xs text-slate-400 transition hover:text-emerald-400 sm:inline"
                        >
                            JSON API
                        </a>
                        {user ? (
                            <Link
                                href="/dashboard"
                                className="rounded-lg bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-slate-950 transition hover:bg-emerald-400"
                            >
                                Open Console
                            </Link>
                        ) : (
                            <>
                                <Link
                                    href="/login"
                                    className="rounded-lg border border-slate-700 px-3.5 py-1.5 text-xs font-medium text-slate-200 transition hover:bg-slate-900"
                                >
                                    Sign In
                                </Link>
                                <Link
                                    href="/register"
                                    className="rounded-lg bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-slate-950 transition hover:bg-emerald-400"
                                >
                                    Get Started
                                </Link>
                            </>
                        )}
                    </nav>
                </div>
            </header>

            <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6">{children}</main>

            <footer className="mt-12 border-t border-slate-900 py-6 text-center text-xs text-slate-500">
                PulseWatch · Real-time HTTP probing, concurrent checks & durable incident escalation workflows in Go.
            </footer>
        </div>
    );
}
