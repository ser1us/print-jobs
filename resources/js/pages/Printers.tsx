import { Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState, type SubmitEvent } from 'react';
import { Field, input, primaryButton, Swatch } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';
import type { Filament, Printer as PublicPrinter } from '../types/print';

type Printer = PublicPrinter & { serial: string };
type LoadedSpool = { id: number; filament: Filament; remaining: number; slot: string };
/** By printer id. It is null when Spoolman can't be reached, and undefined while loading. */
type Loaded = Record<number, LoadedSpool[]> | null;

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

export default function Printers({ printers, loaded }: { printers: Printer[]; loaded?: Loaded }) {
    const t = useT();
    const [editing, setEditing] = useState<Printer | 'new' | null>(null);

    return (
        <AppLayout title={t('Printers')}>
            <div className="flex max-w-xl flex-col gap-6">
                <div className="flex flex-col gap-1">
                    <h1 className="text-2xl font-semibold">{t('Printers')}</h1>
                    <p className="text-sm text-stone-600">
                        {t(
                            'A new print is given to the smallest printer that it fits on. You can change it on the board.',
                        )}
                    </p>
                </div>
                {printers.length === 0 && <p>{t('No printers yet.')}</p>}
                {printers.length > 0 && (
                    <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white text-sm">
                        {printers.map((printer) => (
                            <li
                                key={printer.id}
                                className="flex flex-wrap items-center justify-between gap-3 px-4 py-3"
                            >
                                <span className="min-w-0 break-words">
                                    <span className="block font-medium">{printer.name}</span>
                                    <span className="text-stone-600">
                                        {printer.width} × {printer.depth} × {printer.height} mm ·{' '}
                                        {t('Filaments: :count', { count: printer.colors })}
                                    </span>
                                </span>
                                <span className="flex gap-2">
                                    <button type="button" onClick={() => setEditing(printer)} className={smallButton}>
                                        {t('Edit')}
                                    </button>
                                    <Link
                                        href={`/printers/${printer.id}`}
                                        method="delete"
                                        as="button"
                                        preserveScroll
                                        onBefore={() =>
                                            confirm(
                                                t(
                                                    'Remove this printer? Its prints stay, but no longer have a printer.',
                                                ),
                                            )
                                        }
                                        className={smallButton}
                                    >
                                        {t('Remove')}
                                    </Link>
                                </span>
                                <LoadedSpools spools={loaded && (loaded[printer.id] ?? [])} />
                            </li>
                        ))}
                    </ul>
                )}
                <button type="button" onClick={() => setEditing('new')} className={`${primaryButton} self-start`}>
                    {t('Add printer')}
                </button>
            </div>
            {editing && (
                <PrinterDialog printer={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />
            )}
        </AppLayout>
    );
}

function LoadedSpools({ spools }: { spools?: LoadedSpool[] | null }) {
    const t = useT();
    if (!spools?.length) {
        return (
            <p className="w-full text-stone-600">
                {t(
                    spools === undefined
                        ? 'Checking stock…'
                        : spools === null
                          ? 'Stock unavailable'
                          : 'Spoolman shows no spool in this printer.',
                )}
            </p>
        );
    }

    return (
        <ul aria-label={t('Loaded spools')} className="flex w-full flex-col gap-2">
            {spools.map(({ id, filament, remaining, slot }) => (
                <li key={id} className="flex items-center gap-3">
                    <Swatch colors={filament.colors} />
                    <span className="min-w-0 flex-1 break-words">
                        <span className="block">
                            {slot && <strong className="font-medium">{slot} · </strong>}
                            {filament.name}
                        </span>
                        <span className="text-stone-600">
                            {filament.vendor} {filament.material} ·{' '}
                            {t(':grams g left', { grams: Math.floor(remaining) })} · {t('Spool #:id', { id })}
                        </span>
                    </span>
                </li>
            ))}
        </ul>
    );
}

function PrinterDialog({ printer, onClose }: { printer?: Printer; onClose: () => void }) {
    const t = useT();
    const dialog = useRef<HTMLDialogElement>(null);
    const { data, setData, post, put, processing, errors } = useForm({
        name: printer?.name ?? '',
        width: String(printer?.width ?? ''),
        depth: String(printer?.depth ?? ''),
        height: String(printer?.height ?? ''),
        colors: String(printer?.colors ?? 1),
        serial: printer?.serial ?? '',
    });

    useEffect(() => dialog.current?.showModal(), []);

    function submit(event: SubmitEvent) {
        event.preventDefault();
        const options = { preserveScroll: true, preserveState: true, onSuccess: onClose };
        if (printer) put(`/printers/${printer.id}`, options);
        else post('/printers', options);
    }

    const number = (name: 'width' | 'depth' | 'height' | 'colors', max: number, step: number | 'any') => (
        <input
            name={name}
            type="number"
            min={1}
            max={max}
            step={step}
            required
            value={data[name]}
            onChange={(event) => setData(name, event.target.value)}
            className={input}
        />
    );

    return (
        <dialog
            ref={dialog}
            aria-labelledby="printer-title"
            onClose={onClose}
            className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
        >
            <form onSubmit={submit} className="flex flex-col gap-4">
                <h2 id="printer-title" className="font-semibold">
                    {t(printer ? 'Edit printer' : 'Add printer')}
                </h2>
                <Field label={t('Name')} error={errors.name}>
                    <input
                        name="name"
                        maxLength={100}
                        required
                        value={data.name}
                        onChange={(event) => setData('name', event.target.value)}
                        className={input}
                    />
                </Field>
                <div className="grid grid-cols-3 gap-3">
                    <Field label={t('Width (mm)')} error={errors.width}>
                        {number('width', 5000, 'any')}
                    </Field>
                    <Field label={t('Depth (mm)')} error={errors.depth}>
                        {number('depth', 5000, 'any')}
                    </Field>
                    <Field label={t('Height (mm)')} error={errors.height}>
                        {number('height', 5000, 'any')}
                    </Field>
                </div>
                <Field label={t('Filaments in one print')} error={errors.colors}>
                    {number('colors', 64, 1)}
                </Field>
                <div className="flex flex-col gap-1">
                    <Field label={t('Serial number (optional)')} error={errors.serial}>
                        <input
                            name="serial"
                            maxLength={100}
                            autoComplete="off"
                            value={data.serial}
                            onChange={(event) => setData('serial', event.target.value)}
                            className={input}
                        />
                    </Field>
                    <p className="text-xs text-stone-600">
                        {t('Only for printers that OpenSpoolman watches. The board then shows which spool is loaded.')}
                    </p>
                </div>
                <div className="flex justify-end gap-3">
                    <button type="button" onClick={() => dialog.current?.close()} className={smallButton}>
                        {t('Cancel')}
                    </button>
                    <button disabled={processing} className={primaryButton}>
                        {t('Save')}
                    </button>
                </div>
            </form>
        </dialog>
    );
}
