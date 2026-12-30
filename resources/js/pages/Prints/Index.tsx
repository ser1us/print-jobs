import { Link, usePoll } from '@inertiajs/react';
import { primaryButton, StatusBadge, Swatch } from '../../components/ui';
import { UnreadComments } from '../../components/UnreadComments';
import { useT } from '../../lang';
import AppLayout from '../../layouts/AppLayout';
import { aheadText, francs, owed, type Print, type UnreadComment } from '../../types/print';

interface Props {
    prints: Print[];
    unread: UnreadComment[];
    /** How many prints come first, by print id. It's only there for prints that still wait. */
    ahead: Record<number, number>;
}

export default function Index({ prints, unread, ahead }: Props) {
    const t = useT();
    usePoll(30_000, { only: ['prints', 'unread', 'ahead', 'auth'] });

    return (
        <AppLayout title={t('Prints')}>
            <div className="flex items-center justify-between gap-4">
                <h1 className="text-2xl font-semibold">{t('Your prints')}</h1>
                <Link href="/prints/create" className={primaryButton}>
                    {t('New print')}
                </Link>
            </div>
            <UnreadComments unread={unread} />
            {prints.length === 0 ? (
                <p className="text-stone-600">{t('Nothing here yet. Start by uploading a 3MF or STL file.')}</p>
            ) : (
                <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    {prints.map((print) => (
                        <li key={print.id}>
                            <Link
                                href={`/prints/${print.id}`}
                                className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 hover:bg-stone-50"
                            >
                                <Swatch
                                    colors={print.filaments?.flatMap((filament) => filament.colors.slice(0, 1)) ?? []}
                                />
                                <span className="min-w-40 flex-1">
                                    <span className="block font-medium break-words">{print.title}</span>
                                    <span className="text-sm text-stone-600">
                                        #{print.id}
                                        {print.quantity > 1 && ` · ${t(':count copies', { count: print.quantity })}`}
                                        {!!print.comments_count &&
                                            ` · ${t('Comments: :count', { count: print.comments_count })}`}
                                    </span>
                                    {ahead[print.id] !== undefined && (
                                        <span className="block text-sm text-stone-600">
                                            {aheadText(t, ahead[print.id])}
                                        </span>
                                    )}
                                </span>
                                <span className="text-sm tabular-nums">
                                    {print.price_rappen !== null && print.status !== 'submitted'
                                        ? `${francs(print.price_rappen)}${print.paid_at ? ` · ${t('paid')}` : owed(print) ? ` · ${t('Not paid')}` : ''}`
                                        : print.estimate_rappen !== null &&
                                          t('about :price + work', { price: francs(print.estimate_rappen) })}
                                </span>
                                <StatusBadge print={print} />
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
