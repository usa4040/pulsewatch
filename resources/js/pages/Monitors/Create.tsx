import { Link } from '@inertiajs/react';
import { MonitorForm } from '../../components/MonitorForm';
import { AppLayout } from '../../layouts/AppLayout';

export default function MonitorsCreate() {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl">
                <div className="mb-6">
                    <Link href="/dashboard" className="text-xs font-medium text-slate-400 hover:text-slate-200">
                        ← Back to Monitors
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight text-white">Create Monitor</h1>
                    <p className="mt-1 text-sm text-slate-400">
                        Configure an HTTP endpoint probe, status assertions, and incident failure threshold.
                    </p>
                </div>

                <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                    <MonitorForm
                        action="/monitors"
                        method="post"
                        submitLabel="Create Monitor"
                        cancelHref="/dashboard"
                    />
                </div>
            </div>
        </AppLayout>
    );
}
