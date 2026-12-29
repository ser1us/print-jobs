import { usePoll } from '@inertiajs/react';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';

export default function Waiting({ blocked }: { blocked: boolean }) {
    const t = useT();
    usePoll(15_000);

    return (
        <AppLayout title={t(blocked ? 'No access' : 'Waiting for approval')}>
            <div className="mx-auto flex max-w-md flex-col gap-3 pt-12">
                <h1 className="text-2xl font-semibold">
                    {t(blocked ? "You don't have access" : 'Your account is waiting for approval')}
                </h1>
                <p className="text-stone-600">
                    {t(
                        blocked
                            ? "This account can't request prints here."
                            : "Once you're approved, you can upload a model and order a print. This page updates by itself.",
                    )}
                </p>
            </div>
        </AppLayout>
    );
}
