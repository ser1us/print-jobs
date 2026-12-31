import { router } from '@inertiajs/react';
import { useState } from 'react';
import { useT } from '../lang';
import { printSlots, type FilamentOption, type Print } from '../types/print';
import { Swatch } from './ui';

interface Props {
    print: Print;
    /** It is null when Spoolman can't be reached, and undefined while loading. */
    filaments?: FilamentOption[] | null;
}

/** Lets an admin pick the filament for each colour of a print that somebody sent. */
export function FilamentChoice({ print, filaments }: Props) {
    const t = useT();
    const [error, setError] = useState('');
    const [saving, setSaving] = useState(false);
    const ids = print.filaments?.map((filament) => filament.id) ?? [];

    function choose(slot: number, id: number) {
        setError('');
        setSaving(true);
        router.put(
            `/prints/${print.id}/filaments`,
            { filament_ids: ids.map((current, index) => (index === slot ? id : current)) },
            {
                preserveScroll: true,
                preserveState: true,
                only: ['print', 'stock'],
                onError: (errors) => setError(Object.values(errors)[0]),
                onFinish: () => setSaving(false),
            },
        );
    }

    return (
        <div className="flex flex-col gap-2 text-sm">
            <span className="font-medium">{t('Filament')}</span>
            {print.color_wishes && (
                <p className="text-stone-600">
                    {t('The customer only picked the colour. Choose the filament that fits best.')}
                </p>
            )}
            {filaments === null && <p className="text-stone-600">{t('Stock unavailable')}</p>}
            {printSlots(print).map((_, slot) => {
                const current = print.filaments?.[slot];
                const gone = current && !filaments?.some((filament) => filament.id === current.id);

                return (
                    <div key={slot} className="flex items-center gap-2">
                        {print.color_wishes && <Swatch colors={[print.color_wishes[slot]]} />}
                        <select
                            aria-label={t('Filament for colour :number', { number: slot + 1 })}
                            value={current?.id ?? ''}
                            disabled={!filaments || saving}
                            onChange={(event) => choose(slot, Number(event.target.value))}
                            className="w-full min-w-0 rounded-md border border-stone-300 bg-white px-2 py-1.5"
                        >
                            {gone && (
                                <option value={current.id}>
                                    {current.vendor} {current.name} ({current.material})
                                </option>
                            )}
                            {filaments?.map((filament) => (
                                <option key={filament.id} value={filament.id}>
                                    {filament.vendor} {filament.name} ({filament.material}) ·{' '}
                                    {t(':grams g left', { grams: Math.floor(filament.remaining) })}
                                </option>
                            ))}
                        </select>
                    </div>
                );
            })}
            {error && <p className="text-red-700">{error}</p>}
        </div>
    );
}
