import { Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState, type SubmitEvent } from 'react';
import { Field, input, primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';
import { francs, type DeliveryFee } from '../types/print';

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

const zones = [
    { zone: 'domestic', label: 'Switzerland and Liechtenstein' },
    { zone: 'abroad', label: 'Abroad' },
] as const;

export default function DeliveryFees({ fees }: { fees: DeliveryFee[] }) {
    const t = useT();
    const [editing, setEditing] = useState<DeliveryFee | 'new' | null>(null);

    return (
        <AppLayout title={t('Delivery fees')}>
            <div className="flex max-w-xl flex-col gap-6">
                <div className="flex flex-col gap-1">
                    <h1 className="text-2xl font-semibold">{t('Delivery fees')}</h1>
                    <p className="text-sm text-stone-600">
                        {t(
                            'The fee is suggested when you set the price of a print that is sent. The weight is that of the print and 250 g of packaging.',
                        )}
                    </p>
                </div>
                {zones.map(({ zone, label }) => {
                    const shown = fees.filter((fee) => fee.zone === zone);

                    return (
                        <section key={zone} aria-label={t(label)} className="flex flex-col gap-3 text-sm">
                            <h2 className="text-base font-semibold">{t(label)}</h2>
                            {shown.length === 0 && (
                                <p className="text-stone-600">
                                    {t('No fees yet. You enter the delivery yourself when you set a price.')}
                                </p>
                            )}
                            {shown.length > 0 && (
                                <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                                    {shown.map((fee) => (
                                        <li key={fee.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                                            <span className="flex-1">
                                                {t('up to :weight kg', { weight: fee.max_grams / 1000 })}
                                            </span>
                                            <span className="font-medium tabular-nums">{francs(fee.rappen)}</span>
                                            <span className="flex gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => setEditing(fee)}
                                                    className={smallButton}
                                                >
                                                    {t('Edit')}
                                                </button>
                                                <Link
                                                    href={`/delivery-fees/${fee.id}`}
                                                    method="delete"
                                                    as="button"
                                                    preserveScroll
                                                    onBefore={() => confirm(t('Remove this fee?'))}
                                                    className={smallButton}
                                                >
                                                    {t('Remove')}
                                                </Link>
                                            </span>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </section>
                    );
                })}
                <button type="button" onClick={() => setEditing('new')} className={`${primaryButton} self-start`}>
                    {t('Add fee')}
                </button>
            </div>
            {editing && <FeeDialog fee={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />}
        </AppLayout>
    );
}

function FeeDialog({ fee, onClose }: { fee?: DeliveryFee; onClose: () => void }) {
    const t = useT();
    const dialog = useRef<HTMLDialogElement>(null);
    const { data, setData, post, put, processing, errors } = useForm({
        zone: fee?.zone ?? 'domestic',
        kilograms: fee ? String(fee.max_grams / 1000) : '',
        price: fee ? (fee.rappen / 100).toFixed(2) : '',
    });

    useEffect(() => dialog.current?.showModal(), []);

    function submit(event: SubmitEvent) {
        event.preventDefault();
        const options = { preserveScroll: true, preserveState: true, onSuccess: onClose };
        if (fee) put(`/delivery-fees/${fee.id}`, options);
        else post('/delivery-fees', options);
    }

    return (
        <dialog
            ref={dialog}
            aria-labelledby="fee-title"
            onClose={onClose}
            className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
        >
            <form onSubmit={submit} className="flex flex-col gap-4">
                <h2 id="fee-title" className="font-semibold">
                    {t(fee ? 'Edit fee' : 'Add fee')}
                </h2>
                <Field label={t('Destination')} error={errors.zone}>
                    <select
                        name="zone"
                        value={data.zone}
                        onChange={(event) => setData('zone', event.target.value as DeliveryFee['zone'])}
                        className={input}
                    >
                        {zones.map(({ zone, label }) => (
                            <option key={zone} value={zone}>
                                {t(label)}
                            </option>
                        ))}
                    </select>
                </Field>
                <div className="grid grid-cols-2 gap-3">
                    <Field label={t('Up to (kg)')} error={errors.kilograms}>
                        <input
                            name="kilograms"
                            type="number"
                            min={0.01}
                            max={1000}
                            step="any"
                            required
                            value={data.kilograms}
                            onChange={(event) => setData('kilograms', event.target.value)}
                            className={input}
                        />
                    </Field>
                    <Field label={t('Price (CHF)')} error={errors.price}>
                        <input
                            name="price"
                            type="number"
                            min={0}
                            max={1000}
                            step={0.05}
                            required
                            value={data.price}
                            onChange={(event) => setData('price', event.target.value)}
                            className={input}
                        />
                    </Field>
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
