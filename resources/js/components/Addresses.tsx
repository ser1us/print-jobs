import { Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState, type SubmitEvent } from 'react';
import { useLocale, useT } from '../lang';
import { countries, countryName, type Address, type AddressKind, type PostalAddress } from '../types/address';
import { Field, input, primaryButton, secondaryButton } from './ui';

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

export function AddressLines({ address }: { address: PostalAddress }) {
    const locale = useLocale();

    return (
        <span className="block min-w-0 break-words">
            <span className="block">{address.name}</span>
            <span className="block text-stone-600">
                {[address.street, address.house_number].filter(Boolean).join(' ')}, {address.zip} {address.city}
                {address.country !== 'CH' && `, ${countryName(address.country, locale)}`}
            </span>
        </span>
    );
}

interface DialogProps {
    kind: AddressKind;
    address?: Address;
    onClose: () => void;
    onSaved?: (addresses: Address[]) => void;
}

/** Adds an address, or changes the given one. Render it outside of other forms. */
export function AddressDialog({ kind, address, onClose, onSaved }: DialogProps) {
    const t = useT();
    const locale = useLocale();
    const dialog = useRef<HTMLDialogElement>(null);
    const [both, setBoth] = useState(false);
    const { data, setData, transform, post, put, processing, errors } = useForm({
        name: address?.name ?? '',
        street: address?.street ?? '',
        house_number: address?.house_number ?? '',
        zip: address?.zip ?? '',
        city: address?.city ?? '',
        country: address?.country ?? 'CH',
    });

    useEffect(() => dialog.current?.showModal(), []);

    function submit(event: SubmitEvent) {
        event.preventDefault();
        const options = {
            preserveScroll: true,
            preserveState: true,
            onSuccess: ({ props }: { props: Record<string, unknown> }) => {
                onSaved?.(props.addresses as Address[]);
                onClose();
            },
        };
        if (address) {
            put(`/addresses/${address.id}`, options);
        } else {
            transform((values) => ({ ...values, kinds: both ? ['delivery', 'billing'] : [kind] }));
            post('/addresses', options);
        }
    }

    const text = (name: keyof typeof data, maxLength: number, autoComplete?: string) => ({
        name,
        maxLength,
        autoComplete,
        value: data[name],
        onChange: (event: { target: { value: string } }) => setData(name, event.target.value),
        className: input,
    });

    return (
        <dialog
            ref={dialog}
            aria-labelledby="address-title"
            onClose={onClose}
            className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
        >
            <form onSubmit={submit} className="flex flex-col gap-4">
                <h2 id="address-title" className="font-semibold">
                    {t(kind === 'delivery' ? 'Delivery address' : 'Billing address')}
                </h2>
                <Field label={t('Name')} error={errors.name}>
                    <input {...text('name', 70, 'name')} required />
                </Field>
                <div className="grid grid-cols-[1fr_6rem] gap-3">
                    <Field label={t('Street')} error={errors.street}>
                        <input {...text('street', 70)} required />
                    </Field>
                    <Field label={t('Number')} error={errors.house_number}>
                        <input {...text('house_number', 16)} />
                    </Field>
                </div>
                <div className="grid grid-cols-[6rem_1fr] gap-3">
                    <Field label={t('Postcode')} error={errors.zip}>
                        <input {...text('zip', 16, 'postal-code')} required />
                    </Field>
                    <Field label={t('Town')} error={errors.city}>
                        <input {...text('city', 35, 'address-level2')} required />
                    </Field>
                </div>
                <Field label={t('Country')} error={errors.country}>
                    <select {...text('country', 2, 'country')}>
                        {countries.map((code) => (
                            <option key={code} value={code}>
                                {countryName(code, locale)}
                            </option>
                        ))}
                    </select>
                </Field>
                {!address && (
                    <label className="flex items-center gap-2 text-sm">
                        <input type="checkbox" checked={both} onChange={(event) => setBoth(event.target.checked)} />
                        {t(kind === 'delivery' ? 'Also save as a billing address' : 'Also save as a delivery address')}
                    </label>
                )}
                <div className="flex justify-end gap-3">
                    <button type="button" onClick={() => dialog.current?.close()} className={smallButton}>
                        {t('Cancel')}
                    </button>
                    <button disabled={processing} className={primaryButton}>
                        {t('Save address')}
                    </button>
                </div>
            </form>
        </dialog>
    );
}

export function AddressBook({ kind, addresses }: { kind: AddressKind; addresses: Address[] }) {
    const t = useT();
    const [editing, setEditing] = useState<Address | 'new' | null>(null);
    const shown = addresses.filter((address) => address.kind === kind);
    const title = t(kind === 'delivery' ? 'Delivery addresses' : 'Billing addresses');

    return (
        <section aria-label={title} className="flex flex-col gap-4 text-sm">
            <h3 className="font-medium">{title}</h3>
            {shown.length === 0 && <p className="text-stone-600">{t('None saved yet.')}</p>}
            {shown.length > 0 && (
                <ul className="flex flex-col gap-3">
                    {shown.map((address) => (
                        <li key={address.id} className="flex items-start justify-between gap-3">
                            <AddressLines address={address} />
                            <span className="flex shrink-0 gap-2">
                                <button type="button" onClick={() => setEditing(address)} className={smallButton}>
                                    {t('Edit')}
                                </button>
                                <Link
                                    href={`/addresses/${address.id}`}
                                    method="delete"
                                    as="button"
                                    preserveScroll
                                    onBefore={() => confirm(t('Remove this address? Prints you already sent keep it.'))}
                                    className={smallButton}
                                >
                                    {t('Remove')}
                                </Link>
                            </span>
                        </li>
                    ))}
                </ul>
            )}
            <button type="button" onClick={() => setEditing('new')} className={`${secondaryButton} self-start`}>
                {t('Add address')}
            </button>
            {editing && (
                <AddressDialog
                    kind={kind}
                    address={editing === 'new' ? undefined : editing}
                    onClose={() => setEditing(null)}
                />
            )}
        </section>
    );
}

interface PickerProps {
    kind: AddressKind;
    addresses: Address[];
    value: number | null;
    error?: string;
    onChange: (id: number | null) => void;
    onAdd: () => void;
}

export function AddressPicker({ kind, addresses, value, error, onChange, onAdd }: PickerProps) {
    const t = useT();
    const shown = addresses.filter((address) => address.kind === kind);
    const option = 'flex cursor-pointer items-start gap-3 px-3 py-2 has-checked:bg-teal-50';

    return (
        <fieldset className="flex flex-col gap-1.5 text-sm">
            <legend className="mb-1.5 font-medium">
                {t(kind === 'delivery' ? 'Pickup or delivery' : 'Billing address (optional)')}
            </legend>
            <div className="max-h-60 divide-y divide-stone-200 overflow-y-auto rounded-md border border-stone-300 bg-white">
                <label className={option}>
                    <input
                        type="radio"
                        name={`${kind}_address`}
                        checked={value === null}
                        onChange={() => onChange(null)}
                        className="mt-1"
                    />
                    {t(kind === 'delivery' ? "I'll pick it up" : 'No billing address')}
                </label>
                {shown.map((address) => (
                    <label key={address.id} className={option}>
                        <input
                            type="radio"
                            name={`${kind}_address`}
                            checked={value === address.id}
                            onChange={() => onChange(address.id)}
                            className="mt-1"
                        />
                        <AddressLines address={address} />
                    </label>
                ))}
            </div>
            <button type="button" onClick={onAdd} className="cursor-pointer self-start text-teal-800 underline">
                {t(kind === 'delivery' ? 'Add a delivery address' : 'Add a billing address')}
            </button>
            {error && <span className="text-red-700">{error}</span>}
        </fieldset>
    );
}
