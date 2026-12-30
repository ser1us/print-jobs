import { usePage } from '@inertiajs/react';
import { PrintList } from '../components/PrintList';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';
import type { Print } from '../types/print';

interface Props {
    query: string;
    prints: Print[];
    /** All that was found, which can be more than the prints listed. */
    total: number;
}

export default function Search({ query, prints, total }: Props) {
    const t = useT();
    const { auth } = usePage<{ auth: { admin: boolean } }>().props;

    return (
        <AppLayout title={t('Search')}>
            <h1 className="text-2xl font-semibold break-words">
                {query ? t('Results for “:query”', { query }) : t('Search')}
            </h1>
            <p className="text-sm text-stone-600">
                {t(
                    auth.admin
                        ? 'Finds titles, people, filaments, notes, tracking numbers and print numbers like #12.'
                        : 'Finds titles, filaments, notes, tracking numbers and print numbers like #12.',
                )}
            </p>
            {prints.length > 0 && <PrintList prints={prints} customers={auth.admin} />}
            {query && prints.length === 0 && <p>{t('Nothing found.')}</p>}
            {total > prints.length && (
                <p className="text-sm text-stone-600">
                    {t('Showing the newest :count of :total.', { count: prints.length, total })}
                </p>
            )}
        </AppLayout>
    );
}
