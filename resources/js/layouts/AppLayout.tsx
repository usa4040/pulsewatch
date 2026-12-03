import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { SharedPageProps } from '../types/pulsewatch';

export function AppLayout({ children }: { children: ReactNode }) {
    const page = usePage<SharedPageProps>();
    const user = page.props.auth?.user;
    const toast = page.flash?.toast;
    const url = page.url;

    const navItems = [
        { href: '/dashboard', label: 'Monitors', active: url.startsWith('/dashboard') || url.startsWith('/monitors') },
        { href: '/incidents', label: 'Incidents', active: url.startsWith('/incidents') },
        { href: '/', label: 'Public Status', active: url === '/' || url.startsWith('/status') },
    ];

    return (
        <div className="min-h-screen bg-slate-950 text-slate-100">
            <header className="sticky top-0 z-30 border-b border-slate-800/80 bg-slate-950/90 backdrop-blur">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
                    <div className="flex items-center gap-6">
                        <Link href="/dashboard" className="flex items-center gap-2.5 text-slate-100">
                            <span className="flex size-8 items-center justify-center rounded-lg bg-emerald-500/15 ring-1 ring-emerald-500/40">
                                <span className="size-2.5 rounded-full bg-emerald-400 shadow-[0_0_10px_#10b981]" />
                            </span>
                            <span className="text-base font-semibold tracking-tight">PulseWatch</span>
                        </Link>

                        <nav className="flex items-center gap-1">
                            {navItems.map((item) => (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    className={`rounded-lg px-3 py-1.5 text-sm font-medium transition ${
                                        item.active
                                            ? 'bg-slate-800/90 text-white'
                                            : 'text-slate-400 hover:bg-slate-900 hover:text-slate-200'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </div>

                    <div className="flex items-center gap-3">
                        {user && (
                            <span className="hidden text-xs text-slate-400 sm:inline">
                                {user.name} <span className="text-slate-600">({user.email})</span>
                            </span>
                        )}
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="rounded-lg border border-slate-800 px-3 py-1.5 text-xs font-medium text-slate-300 transition hover:border-slate-700 hover:bg-slate-900 hover:text-white"
                        >
                            Sign Out
                        </button>
                    </div>
                </div>
            </header>

            <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="mb-6 flex items-center justify-between rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-200"
                    >
                        <span>{toast}</span>
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}
