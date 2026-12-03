import { Link } from '@inertiajs/react';
import { MonitorForm } from '../../components/MonitorForm';
import { AppLayout } from '../../layouts/AppLayout';

export default function MonitorsCreate() {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl">
                <div className="mb-6">
                    <Link href="/dashboard" className="text-xs font-medium text-slate-400 hover:text-slate-200">
                        ← モニター一覧に戻る
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight text-white">新規モニター作成</h1>
                    <p className="mt-1 text-sm text-slate-400">
                        HTTP エンドポイントの監視対象、ステータス判定、障害しきい値を設定します。
                    </p>
                </div>

                <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6">
                    <MonitorForm
                        action="/monitors"
                        method="post"
                        submitLabel="モニターを作成"
                        cancelHref="/dashboard"
                    />
                </div>
            </div>
        </AppLayout>
    );
}
