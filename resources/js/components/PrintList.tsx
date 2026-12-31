import { Link } from '@inertiajs/react';
import { useT } from '../lang';
import { aheadText, francs, owed, type Print } from '../types/print';
import { NeededBy, StatusBadge, Swatch } from './ui';

interface Props {
    prints: Print[];
    /** How many prints come first, by print id. It's only there for prints that still wait. */
    ahead?: Record<number, number>;
    /** Whether to show whose prints they are. */
    customers?: boolean;
}

export function PrintList({ prints, ahead, customers = false }: Props) {
    const t = useT();

    return (
        <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
            {prints.map((print) => (
                <li key={print.id}>
                    <Link
                        href={`/prints/${print.id}`}
                        className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 hover:bg-stone-50"
                    >
                        <Swatch colors={print.filaments?.flatMap((filament) => filament.colors.slice(0, 1)) ?? []} />
                        <span className="min-w-40 flex-1">
                            <span className="block font-medium break-words">{print.title}</span>
                            <span className="text-sm text-stone-600">
                                #{print.id}
                                {customers && print.user && ` · ${print.user.name}`}
                                {print.quantity > 1 && ` · ${t(':count copies', { count: print.quantity })}`}
                                {!!print.comments_count &&
                                    ` · ${t('Comments: :count', { count: print.comments_count })}`}
                            </span>
                            {print.needed_by && (
                                <span className="block text-sm text-stone-600">
                                    <NeededBy print={print} />
                                </span>
                            )}
                            {!customers && print.status === 'quoted' && (
                                <span className="block text-sm font-medium text-amber-800">
                                    {t('Accept the price to get it printed')}
                                </span>
                            )}
                            {ahead?.[print.id] !== undefined && (
                                <span className="block text-sm text-stone-600">{aheadText(t, ahead[print.id])}</span>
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
    );
}
