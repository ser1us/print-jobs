import { router } from '@inertiajs/react';
import { useState, type SubmitEvent } from 'react';
import { useT } from '../lang';
import { requestedColors, type Filament, type FilamentOption, type Print } from '../types/print';
import { Field, input, primaryButton, secondaryButton, Swatch } from './ui';

interface Props {
    print: Print;
    /** It is null when Spoolman can't be reached, and undefined while loading. */
    filaments?: FilamentOption[] | null;
}

/** Lets an admin set what each colour of a print is really made of. */
export function FilamentChoice({ print, filaments }: Props) {
    const t = useT();

    return (
        <section id="filament" aria-label={t('Actual filament')} className="flex flex-col gap-3 text-sm">
            <div>
                <h2 className="font-medium">{t('Actual filament')}</h2>
                <p className="text-stone-600">
                    {t(
                        print.color_wishes
                            ? 'The customer only picked the colour. Choose the filament that fits best.'
                            : 'Change it if you print with something else. The customer sees both.',
                    )}
                </p>
            </div>
            {filaments === null && <p className="text-stone-600">{t('Stock unavailable')}</p>}
            {print.filaments?.map((filament, slot) => (
                <SlotChoice key={slot} print={print} slot={slot} current={filament} filaments={filaments} />
            ))}
        </section>
    );
}

function SlotChoice({ print, slot, current, filaments }: Props & { slot: number; current: Filament }) {
    const t = useT();
    const [describing, setDescribing] = useState(false);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState('');
    const requested = requestedColors(print)?.[slot];
    const listed = filaments?.some((filament) => filament.id === current.id);
    const label = t('Filament for colour :number', { number: slot + 1 });

    function save(choice: { filament_id: number } | { name: string; material: string; color: string }) {
        setError('');
        setSaving(true);
        router.put(
            `/prints/${print.id}/filaments`,
            { slot, ...choice },
            {
                preserveScroll: true,
                preserveState: true,
                only: ['print', 'stock'],
                onSuccess: () => setDescribing(false),
                onError: (errors) => setError(Object.values(errors)[0]),
                onFinish: () => setSaving(false),
            },
        );
    }

    function describe(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const text = (name: string) => (form.get(name) as string).trim();
        save({ name: text('name'), material: text('material'), color: text('color') });
    }

    return (
        <div className="flex flex-col gap-3">
            <div className="flex items-center gap-2">
                {requested && (
                    <>
                        <Swatch colors={requested} />
                        <span aria-hidden>→</span>
                    </>
                )}
                <Swatch colors={current.colors} />
                <select
                    aria-label={label}
                    value={describing ? 'other' : current.id}
                    disabled={filaments === undefined || saving}
                    onChange={({ target }) => {
                        setDescribing(target.value === 'other');
                        if (target.value !== 'other' && Number(target.value) !== current.id) {
                            save({ filament_id: Number(target.value) });
                        }
                    }}
                    className="w-full min-w-0 rounded-md border border-stone-300 bg-white px-2 py-1.5"
                >
                    {!listed && (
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
                    <option value="other">{t('Not in Spoolman…')}</option>
                </select>
            </div>
            {describing && (
                <form
                    onSubmit={describe}
                    className="flex flex-col gap-3 rounded-md border border-stone-300 bg-white p-3"
                >
                    <Field label={t('Name')}>
                        <input name="name" required maxLength={100} autoComplete="off" className={input} />
                    </Field>
                    <Field label={t('Material')}>
                        <input
                            name="material"
                            required
                            maxLength={50}
                            autoComplete="off"
                            defaultValue={current.material}
                            className={input}
                        />
                    </Field>
                    <Field label={t('Colour')}>
                        <input
                            name="color"
                            type="color"
                            defaultValue={(requested ?? current.colors)[0]?.toLowerCase() ?? '#ffffff'}
                            className="h-10 w-14 cursor-pointer rounded-md border border-stone-300 bg-white p-1"
                        />
                    </Field>
                    <div className="flex gap-3">
                        <button disabled={saving} className={primaryButton}>
                            {t('Save')}
                        </button>
                        <button type="button" onClick={() => setDescribing(false)} className={secondaryButton}>
                            {t('Cancel')}
                        </button>
                    </div>
                </form>
            )}
            {error && (
                <p role="alert" className="text-red-700">
                    {error}
                </p>
            )}
        </div>
    );
}
