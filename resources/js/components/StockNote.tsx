import { useT } from '../lang';
import type { Filament, Stock } from '../types/print';

function shopUrl(filament: Filament): string {
    const material = filament.name.toLowerCase().includes(filament.material.toLowerCase()) ? '' : filament.material;
    const words = [filament.vendor, material, filament.name].filter(Boolean).join(' ');

    return `https://www.3djake.ch/de-CH/suche?keyword=${encodeURIComponent(words)}`;
}

/** Tells whether a filament's stock covers this print and the rest of the queue. */
export function StockNote({
    filament,
    stock,
    detail,
}: {
    filament: Filament & { grams: number };
    stock?: Stock;
    detail?: 'admin' | 'customer';
}) {
    const t = useT();

    if (filament.id < 0)
        return detail === 'customer' ? null : <span className="block text-stone-600">{t('Not in Spoolman')}</span>;
    if (stock === undefined) return <span className="block text-stone-600">{t('Checking stock…')}</span>;
    if (stock === null) return <span className="block text-stone-600">{t('Stock unavailable')}</span>;

    const { remaining, queued, spools, locations } = stock[filament.id] ?? {
        remaining: 0,
        queued: 0,
        spools: 0,
        locations: [],
    };
    const grams = Math.floor(remaining);
    const needed = Math.ceil(queued);
    const left = t(':grams g left', { grams });
    const missing = Math.ceil(queued - remaining);
    let warning = '';
    if (filament.grams > remaining || remaining === 0) warning = t('Not enough: :grams g left', { grams });
    else if (missing > 0) warning = t(':grams g left, but the queue needs :needed g', { grams, needed });

    if (detail === 'customer') {
        return (
            <span className={`block ${warning ? 'text-amber-800' : 'text-stone-600'}`}>
                {warning
                    ? t(":grams g left. That isn't enough for all waiting prints, so this may take longer.", { grams })
                    : left}
            </span>
        );
    }

    return (
        <span className="block">
            <span className={`block ${warning ? 'font-medium text-red-700' : 'text-stone-600'}`}>
                {warning || left}
                {spools > 1 && ` ${t('on :count spools', { count: spools })}`}
            </span>
            {detail && !warning && queued > 0 && (
                <span className="block text-stone-600">{t('All open prints need :needed g', { needed })}</span>
            )}
            {locations.length > 0 && (
                <span className="block text-stone-600">{t('Location: :places', { places: locations.join(', ') })}</span>
            )}
            {(warning || detail) && (
                <a
                    href={shopUrl(filament)}
                    target="_blank"
                    rel="noreferrer"
                    draggable={false}
                    className="text-teal-800 underline"
                >
                    {t('Search 3DJake')}
                </a>
            )}
        </span>
    );
}
