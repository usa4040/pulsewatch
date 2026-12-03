import { Link } from '@inertiajs/react';
import { MonitorForm } from '../../components/MonitorForm';
import { AppLayout } from '../../layouts/AppLayout';
import type { Monitor } from '../../types/pulsewatch';

export default function MonitorsEdit({ monitor }: { monitor: Monitor }) {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl">
                <div className="mb-6">
                    <Link
                        href={`/monitors/${monitor.id}`}
                        className="text-xs font-medium text-slate-400 hover:text-slate-200"
                    >
                        ← Back to {monitor.name}
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight text-white">Edit {monitor.name}</h1>
                    <p className="mt-1 text-sm text-slate-400">Update probe target, cadence, or public visibility.</p>
                </div>

                <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                    <MonitorForm
                        action={`/monitors/${monitor.id}`}
                        method="put"
                        submitLabel="Save Changes"
                        cancelHref={`/monitors/${monitor.id}`}
                        monitor={monitor}
                    />
                </div>
            </div>
        </AppLayout>
    );
}
