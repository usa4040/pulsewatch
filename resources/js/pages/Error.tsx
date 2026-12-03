import { Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center bg-slate-950 px-6 text-slate-100">
            <div className="flex items-center gap-4">
                <span className="border-r border-slate-800 pr-4 font-mono text-2xl font-semibold text-emerald-400">
                    {error.status}
                </span>
                <p className="text-sm text-slate-300">{error.message}</p>
            </div>
            <Link
                href="/"
                className="mt-6 rounded-lg border border-slate-800 px-4 py-2 text-xs font-medium text-slate-300 transition hover:bg-slate-900 hover:text-white"
            >
                Return to Status Page
            </Link>
        </div>
    );
}
