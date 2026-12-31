import { router } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { useLocale, useT } from '../lang';
import { loadedOn, longDate, misfit, statusLabel, urgency, type Print, type Printer, type Stock } from '../types/print';

export const primaryButton =
    'inline-flex cursor-pointer items-center justify-center rounded-md bg-teal-700 px-4 py-2 text-sm font-medium text-white hover:bg-teal-800 disabled:cursor-default disabled:opacity-50';

export const secondaryButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-4 py-2 text-sm font-medium hover:bg-stone-100 disabled:cursor-default disabled:opacity-50';

export const input = 'w-full rounded-md border border-stone-300 bg-white px-3 py-2 text-sm';

export function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="flex flex-col gap-1.5 text-sm">
            <span className="font-medium">{label}</span>
            {children}
            {error && <span className="text-red-700">{error}</span>}
        </label>
    );
}

export function StatusBadge({ print }: { print: Print }) {
    const t = useT();

    return (
        <span className="rounded-full bg-stone-200 px-2.5 py-1 text-xs font-medium whitespace-nowrap text-stone-700">
            {t(statusLabel(print))}
        </span>
    );
}

export function NeededBy({ print }: { print: Print }) {
    const t = useT();
    const locale = useLocale();
    if (!print.needed_by) return null;
    const pressing = urgency(print);
    const color = pressing === 'late' ? 'text-red-700' : pressing === 'soon' ? 'text-amber-800' : '';

    return (
        <span className={color}>
            {t('Needed by :date', { date: longDate(print.needed_by, locale) })}
            {pressing && <strong> · {t(pressing === 'late' ? 'Overdue' : 'Soon')}</strong>}
        </span>
    );
}

export function Swatch({ colors }: { colors: string[] }) {
    const stops = colors.length > 0 ? colors : ['#d6d3d1'];
    const background =
        stops.length === 1
            ? stops[0]
            : `linear-gradient(90deg, ${stops.map((c, i) => `${c} ${(i / stops.length) * 100}% ${((i + 1) / stops.length) * 100}%`).join(', ')})`;

    return <span className="size-6 shrink-0 rounded-full border border-stone-300" style={{ background }} />;
}

export function PrinterSelect({ print, printers, stock }: { print: Print; printers: Printer[]; stock?: Stock }) {
    const t = useT();
    const ids = print.filaments?.map((filament) => filament.id) ?? [];
    const chosen = printers.find((printer) => printer.id === print.printer_id);
    const problem = chosen && misfit(print, chosen, ids);

    return (
        <div className="flex flex-col gap-1">
            <select
                aria-label={t('Printer for :title', { title: print.title })}
                value={print.printer_id ?? ''}
                onChange={(event) =>
                    router.put(
                        `/prints/${print.id}/printer`,
                        { printer_id: event.target.value ? Number(event.target.value) : null },
                        { preserveScroll: true, only: ['prints', 'print'], preserveState: true },
                    )
                }
                className="w-full rounded-md border border-stone-300 bg-white px-2 py-1 text-xs"
            >
                <option value="">{t('No printer chosen')}</option>
                {printers.map((printer) => {
                    const reason = misfit(print, printer, ids);
                    const loaded = loadedOn(printer, ids, stock);

                    return (
                        <option key={printer.id} value={printer.id}>
                            {printer.name}
                            {reason && ` (${t(reason)})`}
                            {!reason &&
                                loaded > 0 &&
                                ` (${t('loaded: :count of :total', { count: loaded, total: new Set(ids).size })})`}
                        </option>
                    );
                })}
            </select>
            {problem && (
                <span className="text-xs text-red-700">
                    {t(
                        problem === 'too big'
                            ? 'This print has a part that is too big for this printer.'
                            : 'This print has too many colours for this printer.',
                    )}
                </span>
            )}
        </div>
    );
}
