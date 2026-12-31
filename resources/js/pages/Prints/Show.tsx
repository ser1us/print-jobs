import { Form, Link, useForm, usePage } from '@inertiajs/react';
import { lazy, Suspense, useState, type SubmitEvent } from 'react';
import { AddressDialog, AddressLines, AddressPicker } from '../../components/Addresses';
import { ColorPicker } from '../../components/ColorPicker';
import { PushBanner } from '../../components/PushBanner';
import { FilamentChoice } from '../../components/FilamentChoice';
import { Comments } from '../../components/Comments';
import {
    Field,
    input,
    NeededBy,
    primaryButton,
    PrinterSelect,
    secondaryButton,
    StatusBadge,
    Swatch,
} from '../../components/ui';
import { StockNote } from '../../components/StockNote';
import { closestFilament, colorOptions, isInStock, type EarlierColor } from '../../colors';
import { Rich, useLocale, useT } from '../../lang';
import { Tracking } from '../../components/Tracking';
import AppLayout from '../../layouts/AppLayout';
import type { PushSettings } from '../../push';
import type { Address, AddressKind, PostalAddress } from '../../types/address';
import {
    aheadText,
    canDelete,
    francs,
    misfit,
    deliveryFee,
    needsFilament,
    onlyColors,
    owed,
    priceValues,
    trackingPattern,
    printSlots,
    statusLabel,
    today,
    uniqueFilaments,
    type BankAccount,
    type Comment,
    type Estimate,
    type DeliveryFee,
    type FilamentOption,
    type Print,
    type Printer,
    type Stock,
} from '../../types/print';

const ModelViewer = lazy(() => import('../../components/ModelViewer'));
const QrBill = lazy(() => import('../../components/QrBill'));

interface Props {
    print: Print;
    /** For a draft, and later for admins once they are loaded. */
    filaments?: FilamentOption[] | null;
    /** These are only there while a finished print isn't paid. */
    twintPhone?: string;
    bankAccount?: BankAccount | null;
    printers: Printer[];
    deliveryFees: DeliveryFee[];
    stock?: Stock;
    /** How many prints come first, while this one waits. */
    ahead?: number;
    /** These are only there once the print is sent. */
    comments?: Comment[];
    push?: PushSettings;
    /** These are only there for a draft. */
    addresses?: Address[];
    earlierColors?: EarlierColor[];
    lastDelivery?: PostalAddress | null;
    lastBilling?: PostalAddress | null;
}

const unpicked = '#a8a29e';

function estimateRappen(estimate: Estimate, quantity: number): number {
    return Math.ceil((estimate.filament + estimate.electricity) * quantity * 20 - 1e-6) * 5;
}

export default function Show(props: Props) {
    const { print, filaments, twintPhone, bankAccount, printers, deliveryFees, stock } = props;
    const t = useT();
    const { auth } = usePage<{ auth: { admin: boolean; user: { email: string } } }>().props;
    const slots = printSlots(print);
    const [picked, setPicked] = useState(() => slots.map((_, index) => print.filaments?.[index]?.id ?? 0));
    const [simple, setSimple] = useState(print.color_wishes !== null || print.filaments === null);
    // A model with several colours starts with its own ones...
    const [wishes, setWishes] = useState(() =>
        slots.map((slot, index) => print.color_wishes?.[index] ?? (slots.length > 1 ? slot.color.toLowerCase() : '')),
    );
    const draft = print.status === 'draft';
    const colors = slots.map((slot, index) => {
        const filament = draft
            ? filaments?.find(({ id }) => id === picked[index])
            : onlyColors(print) && !auth.admin
              ? undefined
              : print.filaments?.[index];
        const wish = draft ? simple && wishes[index] : print.color_wishes?.[index];

        return (draft && simple ? wish : (filament?.colors[0] ?? wish)) || slot.color || unpicked;
    });

    function changeMode(toSimple: boolean) {
        if (toSimple) {
            setWishes(
                picked.map(
                    (id, index) =>
                        filaments?.find((filament) => filament.id === id)?.colors[0]?.toLowerCase() ?? wishes[index],
                ),
            );
        } else {
            setPicked(wishes.map((wish) => closestFilament(filaments ?? [], wish)?.id ?? 0));
        }
        setSimple(toSimple);
    }

    return (
        <AppLayout title={print.title}>
            <div className="flex flex-wrap items-center gap-3">
                <h1 className="text-2xl font-semibold break-words">{print.title}</h1>
                <StatusBadge print={print} />
            </div>
            {props.push && <PushBanner settings={props.push} />}
            <div className="grid gap-8 lg:grid-cols-[3fr_2fr]">
                <div className="flex min-w-0 flex-col gap-3">
                    {print.geometry ? (
                        <>
                            <Suspense fallback={<div className="h-80 rounded-lg bg-stone-100 sm:h-[28rem]" />}>
                                <ModelViewer
                                    url={`/prints/${print.id}/mesh`}
                                    colors={colors}
                                    groups={slots.map((slot) => slot.triangles)}
                                />
                            </Suspense>
                            <p className="text-sm text-stone-600">
                                {t(':size mm in total. Drag to rotate, scroll to zoom.', {
                                    size: print.geometry.size.map((side) => Math.round(side)).join(' × '),
                                })}
                            </p>
                        </>
                    ) : (
                        <>
                            {print.image_url && (
                                <img
                                    src={print.image_url}
                                    alt={t('Photo of :title', { title: print.title })}
                                    referrerPolicy="no-referrer"
                                    className="max-h-[28rem] w-full rounded-lg bg-stone-100 object-contain"
                                />
                            )}
                            {print.status === 'draft' ? (
                                <AddFile print={print} />
                            ) : (
                                <p className="text-sm text-stone-600">
                                    {t("There's no 3D preview because only a link was given.")}
                                </p>
                            )}
                        </>
                    )}
                    <div className="flex flex-wrap gap-4 text-sm">
                        {print.source_url && (
                            <a
                                href={print.source_url}
                                target="_blank"
                                rel="noreferrer"
                                className="text-teal-800 underline"
                            >
                                {t("Open the model's page")}
                            </a>
                        )}
                        {print.geometry && (
                            <a href={`/prints/${print.id}/file`} className="text-teal-800 underline">
                                {t('Download file')}
                            </a>
                        )}
                    </div>
                </div>
                <div className="flex min-w-0 flex-col gap-6">
                    {print.status === 'draft' ? (
                        <SubmitForm
                            print={print}
                            filaments={filaments ?? null}
                            printers={printers}
                            deliveryFees={deliveryFees}
                            addresses={props.addresses ?? []}
                            earlierColors={props.earlierColors ?? []}
                            lastDelivery={props.lastDelivery}
                            lastBilling={props.lastBilling}
                            colors={colors}
                            picked={
                                simple ? wishes.map((wish) => closestFilament(filaments ?? [], wish)?.id ?? 0) : picked
                            }
                            onPick={setPicked}
                            simple={simple}
                            onModeChange={changeMode}
                            wishes={wishes}
                            onWish={setWishes}
                        />
                    ) : (
                        <Summary
                            print={print}
                            twintPhone={twintPhone}
                            bankAccount={bankAccount ?? null}
                            admin={auth.admin}
                            ahead={props.ahead}
                        />
                    )}
                    {print.status === 'quoted' &&
                        print.price_rappen !== null &&
                        (print.user?.email === auth.user.email ? (
                            <QuoteAnswer key={print.price_rappen} print={print} rappen={print.price_rappen} />
                        ) : (
                            <p className="rounded-md bg-amber-50 p-4 text-sm text-amber-950">
                                {t('The customer still has to accept this price.')}
                            </p>
                        ))}
                    {needsFilament(print) && print.filaments && (auth.admin || !onlyColors(print)) && (
                        <div className="flex flex-col gap-3 text-sm">
                            <h2 className="font-semibold">{t('Filament stock')}</h2>
                            {uniqueFilaments(print.filaments).map((filament) => (
                                <div key={filament.id}>
                                    {filament.name}
                                    {filament.grams > 0 &&
                                        ` · ${t('needs :grams g', { grams: Math.ceil(filament.grams) })}`}
                                    <StockNote
                                        filament={filament}
                                        stock={stock}
                                        detail={auth.admin ? 'admin' : 'customer'}
                                    />
                                </div>
                            ))}
                        </div>
                    )}
                    {print.status !== 'draft' && print.user?.email === auth.user.email && (
                        <div className="flex flex-wrap gap-3">
                            <Link
                                href={`/prints/${print.id}/reorder`}
                                method="post"
                                as="button"
                                className={secondaryButton}
                            >
                                {t('Order again')}
                            </Link>
                            {canDelete(print) && (
                                <Link
                                    href={`/prints/${print.id}`}
                                    method="delete"
                                    as="button"
                                    onBefore={() =>
                                        confirm(t('Delete this print? Its file and comments are gone for good.'))
                                    }
                                    className={`${secondaryButton} text-red-700`}
                                >
                                    {t('Delete print')}
                                </Link>
                            )}
                        </div>
                    )}
                    {auth.admin && print.status !== 'draft' && (
                        <>
                            {print.status !== 'declined' && print.filaments && (
                                <div className="border-t border-stone-200 pt-6">
                                    <FilamentChoice print={print} filaments={filaments} />
                                </div>
                            )}
                            <div className="flex flex-col gap-1.5 border-t border-stone-200 pt-6 text-sm">
                                <span className="font-medium">{t('Printer')}</span>
                                <PrinterSelect print={print} printers={printers} stock={stock} />
                            </div>
                            <ReviewForm deliveryFees={deliveryFees} key={print.status} print={print} />
                        </>
                    )}
                </div>
            </div>
            {props.comments && <Comments printId={print.id} comments={props.comments} />}
        </AppLayout>
    );
}

function AddFile({ print }: { print: Print }) {
    const t = useT();

    return (
        <Form
            action={`/prints/${print.id}/file`}
            method="post"
            className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-5 text-sm"
        >
            {({ errors, processing }) => (
                <>
                    <p>
                        {t('Want a 3D preview and a price estimate?')}{' '}
                        {print.source_url && (
                            <Rich
                                text=":link and add it here."
                                values={{
                                    link: (
                                        <a
                                            href={print.source_url}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="text-teal-800 underline"
                                        >
                                            {t("Download the 3MF or STL from the model's page")}
                                        </a>
                                    ),
                                }}
                            />
                        )}
                    </p>
                    <Field label={t('3MF or STL file (up to 100 MB)')} error={errors.file}>
                        <input name="file" type="file" accept=".3mf,.stl" required className={input} />
                    </Field>
                    <button disabled={processing} className={`${primaryButton} self-start`}>
                        {t(processing ? 'Reading the model…' : 'Add file')}
                    </button>
                </>
            )}
        </Form>
    );
}

function SubmitForm({
    print,
    filaments,
    printers,
    deliveryFees,
    addresses,
    earlierColors,
    lastDelivery,
    lastBilling,
    colors,
    picked,
    onPick,
    simple,
    onModeChange,
    wishes,
    onWish,
}: {
    print: Print;
    filaments: FilamentOption[] | null;
    printers: Printer[];
    deliveryFees: DeliveryFee[];
    addresses: Address[];
    earlierColors: EarlierColor[];
    lastDelivery?: PostalAddress | null;
    lastBilling?: PostalAddress | null;
    colors: string[];
    picked: number[];
    onPick: (picked: number[]) => void;
    /** Whether the customer only picks colours, and picked holds the closest filaments. */
    simple: boolean;
    onModeChange: (simple: boolean) => void;
    wishes: string[];
    onWish: (wishes: string[]) => void;
}) {
    const t = useT();
    const locale = useLocale();
    const slots = printSlots(print);
    const [active, setActive] = useState(0);
    const [material, setMaterial] = useState('');
    const [adding, setAdding] = useState<AddressKind | null>(null);
    const ofKind = (kind: AddressKind, last?: PostalAddress | null) =>
        addresses.find((address) => address.kind === kind && address.id === last?.id)?.id ?? null;
    const { data, setData, transform, post, processing, errors } = useForm({
        quantity: print.quantity,
        notes: print.notes ?? '',
        needed_by: '',
        quote_requested: print.quote_requested,
        delivery_address_id: ofKind('delivery', lastDelivery),
        billing_address_id: ofKind('billing', lastBilling),
    });
    const problems = errors as Record<string, string | undefined>;

    if (!filaments) {
        return (
            <p className="text-sm text-stone-600">
                {t(
                    "The filament list isn't available right now. Your upload is saved, so reload this page in a moment.",
                )}
            </p>
        );
    }

    const materials = [...new Set(filaments.map((filament) => filament.material))];
    const shown = filaments.filter((filament) => material === '' || filament.material === material);
    const chosen = picked.map((id) => filaments.find((filament) => filament.id === id));
    const complete = chosen.every((filament) => filament !== undefined);
    const most = Math.max(0, ...printers.map((printer) => printer.colors));
    const tooMany = most > 0 && new Set(picked.filter((id) => id > 0)).size > most;
    const total = complete ? totalEstimate(chosen, slots) : null;
    const delivery = addresses.find((address) => address.id === data.delivery_address_id);
    const postage = delivery && total ? deliveryFee(deliveryFees, delivery.country, total.grams * data.quantity) : null;
    const fits = printers.length === 0 || printers.some((printer) => misfit(print, printer, picked) === null);
    const fitsAlone = printers.some((printer) => misfit(print, printer, []) === null);

    function grams(filament: FilamentOption, slot: number): number {
        return slots.reduce(
            (sum, { share }, index) =>
                index === slot || picked[index] === filament.id
                    ? sum + (filament.estimate?.grams ?? 0) * share * data.quantity
                    : sum,
            0,
        );
    }

    // Nobody has decided on the filament yet when only a colour is picked...
    const short = [
        ...new Set(
            (simple ? [] : chosen).flatMap((filament, index) =>
                filament && grams(filament, index) + filament.queued > filament.remaining ? [filament.name] : [],
            ),
        ),
    ];

    function submit(event: SubmitEvent) {
        event.preventDefault();
        transform((values) => ({
            ...values,
            needed_by: values.needed_by || null,
            filament_ids: picked,
            color_wishes: simple ? wishes : null,
        }));
        post(`/prints/${print.id}/submission`);
    }

    return (
        <>
            <form onSubmit={submit} className="flex flex-col gap-5">
                <div
                    role="group"
                    aria-label={t('How to choose')}
                    className="grid grid-cols-2 gap-1 rounded-md bg-stone-200 p-1 text-sm font-medium"
                >
                    {[true, false].map((mode) => (
                        <button
                            key={String(mode)}
                            type="button"
                            aria-pressed={simple === mode}
                            onClick={() => simple !== mode && onModeChange(mode)}
                            className="cursor-pointer rounded px-3 py-1.5 aria-pressed:bg-white aria-pressed:shadow-sm"
                        >
                            {t(mode ? 'Just a colour' : 'Advanced')}
                        </button>
                    ))}
                </div>
                {slots.length > 1 && (
                    <div className="flex flex-col gap-2 text-sm">
                        <p className="font-medium">
                            {t(
                                simple
                                    ? 'This model has :count colours. Pick one for each.'
                                    : 'This model has :count colours. Pick a filament for each.',
                                { count: slots.length },
                            )}
                        </p>
                        <div className="flex flex-wrap gap-2">
                            {slots.map((_, index) => (
                                <button
                                    key={index}
                                    type="button"
                                    aria-pressed={active === index}
                                    onClick={() => setActive(index)}
                                    className="flex cursor-pointer items-center gap-2 rounded-md border border-stone-300 bg-white px-2.5 py-1.5 aria-pressed:border-teal-700 aria-pressed:bg-teal-50"
                                >
                                    <Swatch colors={[colors[index]]} />
                                    {t('Colour :number', { number: index + 1 })}
                                    {chosen[index] && <span aria-label={t('chosen')}>✓</span>}
                                </button>
                            ))}
                        </div>
                        {chosen[active] && (
                            <button
                                type="button"
                                onClick={() =>
                                    simple
                                        ? onWish(wishes.map(() => wishes[active]))
                                        : onPick(picked.map(() => picked[active]))
                                }
                                className="cursor-pointer self-start text-teal-800 underline"
                            >
                                {simple
                                    ? t('Use this colour for everything')
                                    : t('Use :name for everything', { name: chosen[active].name })}
                            </button>
                        )}
                    </div>
                )}
                {simple ? (
                    <fieldset className="flex flex-col gap-2 text-sm">
                        <legend className="mb-1.5 font-medium">
                            {slots.length > 1 ? t('Colour :number', { number: active + 1 }) : t('Colour')}
                        </legend>
                        <ColorPicker
                            options={colorOptions(filaments)}
                            earlier={earlierColors}
                            value={wishes[active]}
                            onChange={(color) => onWish(wishes.map((wish, index) => (index === active ? color : wish)))}
                        />
                        {wishes[active] && !isInStock(filaments, wishes[active]) && (
                            <p className="text-amber-800">
                                {t("This colour isn't in stock, so you may get the closest one.")}
                            </p>
                        )}
                        <p className="rounded-md bg-teal-50 p-3 text-teal-950">
                            <strong className="block font-medium">
                                {t("I'll choose the material that fits best.")}
                            </strong>
                            {t('Does it have to withstand heat, sun or force? Then say so in the notes.')}
                        </p>
                    </fieldset>
                ) : (
                    <>
                        <Field label={t('Material')}>
                            <select
                                value={material}
                                onChange={(event) => setMaterial(event.target.value)}
                                className={input}
                            >
                                <option value="">{t('All materials')}</option>
                                {materials.map((name) => (
                                    <option key={name}>{name}</option>
                                ))}
                            </select>
                        </Field>
                        <fieldset className="flex flex-col gap-1.5 text-sm">
                            <legend className="mb-1.5 font-medium">
                                {slots.length > 1
                                    ? t('Filament for colour :number', { number: active + 1 })
                                    : t('Filament')}
                            </legend>
                            <div className="max-h-72 divide-y divide-stone-200 overflow-y-auto rounded-md border border-stone-300 bg-white">
                                {shown.map((filament) => (
                                    <label
                                        key={filament.id}
                                        className="flex cursor-pointer items-center gap-3 px-3 py-2 has-checked:bg-teal-50"
                                    >
                                        <input
                                            type="radio"
                                            name="filament"
                                            checked={picked[active] === filament.id}
                                            onChange={() =>
                                                onPick(picked.map((id, index) => (index === active ? filament.id : id)))
                                            }
                                        />
                                        <Swatch colors={filament.colors} />
                                        <span className="min-w-0 flex-1">
                                            <span className="block break-words">{filament.name}</span>
                                            <span className="text-stone-600">
                                                {filament.vendor} {filament.material} ·{' '}
                                                {t(':grams g left', { grams: Math.floor(filament.remaining) })}
                                            </span>
                                            <Enough filament={filament} grams={grams(filament, active)} />
                                        </span>
                                    </label>
                                ))}
                            </div>
                            {!print.geometry && (
                                <span className="text-stone-600">
                                    {t('Add the 3MF or STL file to see if there is enough for your print.')}
                                </span>
                            )}
                        </fieldset>
                    </>
                )}
                {(problems.filament_ids || problems.color_wishes || tooMany) && (
                    <div className="text-sm text-red-700">
                        {(problems.filament_ids ?? problems.color_wishes) && (
                            <p>{problems.filament_ids ?? problems.color_wishes}</p>
                        )}
                        {tooMany && (
                            <p>
                                {t(
                                    simple
                                        ? 'A print can use up to :count different colours. Use the same one for some parts.'
                                        : 'A print can use up to :count different filaments. Use the same one for some colours.',
                                    { count: most },
                                )}
                            </p>
                        )}
                    </div>
                )}
                <Field label={t('Copies')} error={errors.quantity}>
                    <input
                        type="number"
                        min={1}
                        max={100}
                        required
                        value={data.quantity || ''}
                        onChange={(event) => setData('quantity', event.target.valueAsNumber || 0)}
                        className={input}
                    />
                </Field>
                <AddressPicker
                    kind="delivery"
                    addresses={addresses}
                    value={data.delivery_address_id}
                    error={errors.delivery_address_id}
                    onChange={(id) => setData('delivery_address_id', id)}
                    onAdd={() => setAdding('delivery')}
                />
                <AddressPicker
                    kind="billing"
                    addresses={addresses}
                    value={data.billing_address_id}
                    error={errors.billing_address_id}
                    onChange={(id) => setData('billing_address_id', id)}
                    onAdd={() => setAdding('billing')}
                />
                <Field label={t('Needed by (optional)')} error={errors.needed_by}>
                    <input
                        type="date"
                        min={today()}
                        value={data.needed_by}
                        onChange={(event) => setData('needed_by', event.target.value)}
                        className={input}
                    />
                    <span className="text-stone-600">{t("A wish and not a promise, but it's good to know.")}</span>
                </Field>
                <Field label={t('Notes (optional)')} error={errors.notes}>
                    <textarea
                        rows={3}
                        maxLength={2000}
                        value={data.notes}
                        onChange={(event) => setData('notes', event.target.value)}
                        className={input}
                    />
                </Field>
                {!fits && !tooMany && (
                    <p className="rounded-md bg-amber-50 p-3 text-sm text-amber-950">
                        {t(
                            fitsAlone
                                ? 'This size and number of colours may not work together on the available printers.'
                                : 'This looks too big for the available printers.',
                        )}{' '}
                        {t('You can still submit it, and it will be checked.')}
                    </p>
                )}
                {short.length > 0 && (
                    <p className="rounded-md bg-amber-50 p-3 text-sm text-amber-950">
                        {t(
                            "There isn't enough :names in stock for this and the prints already waiting. You can still submit it, but it may take longer.",
                            { names: new Intl.ListFormat(locale).format(short) },
                        )}
                    </p>
                )}
                {total && data.quantity > 0 && (
                    <div className="rounded-md bg-stone-100 p-4 text-sm">
                        <p className="text-lg font-semibold tabular-nums">
                            {t('About :price for material', { price: francs(estimateRappen(total, data.quantity)) })}
                        </p>
                        <p className="font-medium">
                            {t(
                                data.delivery_address_id === null || postage !== null
                                    ? 'This is only a rough cost for filament and electricity. Work and time are added on top.'
                                    : 'This is only a rough cost for filament and electricity. Work, time and postage are added on top.',
                            )}
                        </p>
                        {postage !== null && (
                            <p className="font-medium">{t('Delivery is about :price.', { price: francs(postage) })}</p>
                        )}
                        <p className="text-stone-600">
                            {t(
                                "Roughly :grams g of filament and :hours h of printing. You'll get the final price before anything is printed.",
                                {
                                    grams: Math.ceil(total.grams * data.quantity),
                                    hours: Math.max(1, Math.round(total.hours * data.quantity)),
                                },
                            )}
                        </p>
                    </div>
                )}
                <label className="flex cursor-pointer items-start gap-3 rounded-md border border-stone-300 bg-white p-3 text-sm has-checked:border-teal-700 has-checked:bg-teal-50">
                    <input
                        type="checkbox"
                        checked={data.quote_requested}
                        onChange={(event) => setData('quote_requested', event.target.checked)}
                        className="mt-1"
                    />
                    <span>
                        <span className="block font-medium">{t('Send me a quote first')}</span>
                        <span className="text-stone-600">{t('Nothing is printed until you accept the price.')}</span>
                    </span>
                </label>
                <button disabled={processing || !complete || tooMany} className={primaryButton}>
                    {t(data.quote_requested ? 'Request a quote' : 'Submit print')}
                </button>
            </form>
            {adding && (
                <AddressDialog
                    kind={adding}
                    onClose={() => setAdding(null)}
                    onSaved={(saved) => {
                        const newest = (kind: AddressKind) =>
                            saved.findLast(
                                (address) => address.kind === kind && !addresses.some(({ id }) => id === address.id),
                            )?.id;
                        setData((values) => ({
                            ...values,
                            delivery_address_id: newest('delivery') ?? values.delivery_address_id,
                            billing_address_id: newest('billing') ?? values.billing_address_id,
                        }));
                    }}
                />
            )}
            <Link
                href={`/prints/${print.id}`}
                method="delete"
                as="button"
                className="cursor-pointer self-start text-sm text-red-700 hover:underline"
            >
                {t('Delete this draft')}
            </Link>
        </>
    );
}

/** Tells whether the stock covers this print, and the ones that already wait for the same filament. */
function Enough({ filament, grams }: { filament: FilamentOption; grams: number }) {
    const t = useT();
    const needed = Math.ceil(grams);

    if (grams > filament.remaining) {
        return (
            <span className="block text-amber-800">
                {t('Not enough, you need about :grams g. This may take longer.', { grams: needed })}
            </span>
        );
    }
    if (grams + filament.queued > filament.remaining) {
        return (
            <span className="block text-amber-800">
                {t('Other prints are waiting for it too. This may take longer.')}
            </span>
        );
    }
    if (grams === 0) return null;

    return <span className="block text-emerald-800">{t('Enough, you need about :grams g', { grams: needed })}</span>;
}

function totalEstimate(chosen: (FilamentOption | undefined)[], slots: { share: number }[]): Estimate | null {
    const total: Estimate = { grams: 0, hours: 0, filament: 0, electricity: 0 };
    for (const [index, filament] of chosen.entries()) {
        if (!filament?.estimate) return null;
        const { share } = slots[index];
        total.grams += filament.estimate.grams * share;
        total.hours += filament.estimate.hours * share;
        total.filament += filament.estimate.filament * share;
        total.electricity += filament.estimate.electricity * share;
    }

    return total;
}

interface SummaryProps {
    print: Print;
    twintPhone?: string;
    bankAccount: BankAccount | null;
    admin: boolean;
    ahead?: number;
}

function Summary({ print, twintPhone, bankAccount, admin, ahead }: SummaryProps) {
    const t = useT();
    const price = print.status === 'submitted' ? null : print.price_rappen;

    return (
        <>
            <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-3 text-sm">
                {print.user && (
                    <>
                        <dt className="text-stone-600">{t('For')}</dt>
                        <dd className="break-words">
                            {print.user.name} ({print.user.email})
                        </dd>
                    </>
                )}
                {print.color_wishes && (
                    <>
                        <dt className="text-stone-600">{t(onlyColors(print) ? 'Colour' : 'Requested')}</dt>
                        <dd className="flex flex-col gap-2">
                            <span className="flex flex-wrap gap-2">
                                {print.color_wishes.map((color, index) => (
                                    <Swatch key={index} colors={[color]} />
                                ))}
                            </span>
                            {!admin && onlyColors(print) && (
                                <span className="text-stone-600">{t("I'll choose the material that fits best.")}</span>
                            )}
                        </dd>
                    </>
                )}
                {print.requested_filaments && (
                    <>
                        <dt className="text-stone-600">{t('Requested')}</dt>
                        <dd className="flex flex-col gap-2">
                            {uniqueFilaments(print.requested_filaments).map((filament) => (
                                <span key={filament.id} className="flex items-center gap-2">
                                    <Swatch colors={filament.colors} />
                                    {filament.vendor} {filament.name} ({filament.material})
                                </span>
                            ))}
                        </dd>
                    </>
                )}
                {print.filaments && (admin || !onlyColors(print)) && (
                    <>
                        <dt className="text-stone-600">{t('Filament')}</dt>
                        <dd className="flex flex-col gap-2">
                            {uniqueFilaments(print.filaments).map((filament) => (
                                <span key={filament.id} className="flex items-center gap-2">
                                    <Swatch colors={filament.colors} />
                                    {filament.vendor} {filament.name} ({filament.material})
                                </span>
                            ))}
                        </dd>
                    </>
                )}
                {ahead !== undefined && (
                    <>
                        <dt className="text-stone-600">{t('Queue')}</dt>
                        <dd>
                            {aheadText(t, ahead)}
                            <span className="block text-stone-600">{t('The order can still change.')}</span>
                        </dd>
                    </>
                )}
                <dt className="text-stone-600">{t('Copies')}</dt>
                <dd>{print.quantity}</dd>
                <dt className="text-stone-600">{t('Delivery')}</dt>
                <dd>{print.delivery_address ? <AddressLines address={print.delivery_address} /> : t('Pickup')}</dd>
                {print.tracking_code && (
                    <>
                        <dt className="text-stone-600">{t('Tracking number')}</dt>
                        <dd>
                            <Tracking code={print.tracking_code} />
                        </dd>
                    </>
                )}
                {print.billing_address && (
                    <>
                        <dt className="text-stone-600">{t('Billing address')}</dt>
                        <dd>
                            <AddressLines address={print.billing_address} />
                        </dd>
                    </>
                )}
                {print.needed_by && (
                    <>
                        <dt className="text-stone-600">{t('Wish')}</dt>
                        <dd>
                            <NeededBy print={print} />
                        </dd>
                    </>
                )}
                {(print.quote_requested || print.quote_accepted_rappen !== null) && (
                    <>
                        <dt className="text-stone-600">{t('Quote')}</dt>
                        <dd>
                            {print.quote_accepted_rappen === null
                                ? t(print.quote_declined ? 'Turned down by the customer' : 'Requested by the customer')
                                : t('Accepted at :price', { price: francs(print.quote_accepted_rappen) })}
                        </dd>
                    </>
                )}
                {print.notes && (
                    <>
                        <dt className="text-stone-600">{t('Notes')}</dt>
                        <dd className="break-words whitespace-pre-wrap">{print.notes}</dd>
                    </>
                )}
                {print.decline_reason && (
                    <>
                        <dt className="text-stone-600">{t('Declined because')}</dt>
                        <dd className="break-words whitespace-pre-wrap">{print.decline_reason}</dd>
                    </>
                )}
                {print.estimate_rappen !== null && (
                    <>
                        <dt className="text-stone-600">{t('Material estimate')}</dt>
                        <dd>
                            {t('about :price', { price: francs(print.estimate_rappen) })}
                            {price === null && (
                                <span className="block text-stone-600">
                                    {t(
                                        print.delivery_address
                                            ? 'Work, time and postage are added on top.'
                                            : 'Work and time are added on top.',
                                    )}
                                </span>
                            )}
                        </dd>
                    </>
                )}
                <dt className="text-stone-600">{t('Final price')}</dt>
                <dd>
                    <span className="font-semibold">{price === null ? t('Not set yet') : francs(price)}</span>
                    {price !== null && !!print.delivery_rappen && (
                        <span className="block text-stone-600">
                            {t('with :price for delivery', { price: francs(print.delivery_rappen) })}
                        </span>
                    )}
                </dd>
            </dl>
            {price !== null && price > 0 && print.status !== 'declined' && print.status !== 'quoted' && (
                <div className="flex flex-col gap-4 rounded-md bg-stone-100 p-4 text-sm">
                    {print.paid_at ? (
                        <p className="font-medium">{t('Paid. Thank you!')}</p>
                    ) : !owed(print) ? (
                        <p>{t('You can pay once the print is done.')}</p>
                    ) : twintPhone ? (
                        <p>
                            <Rich
                                text="Please TWINT :price to :phone with the message :message."
                                values={{
                                    price: <strong>{francs(price)}</strong>,
                                    phone: <strong>{twintPhone}</strong>,
                                    message: <strong>{t('Print #:id', { id: print.id })}</strong>,
                                }}
                            />
                        </p>
                    ) : (
                        !bankAccount && <p>{t("Payment is by TWINT. You'll be told where to send it.")}</p>
                    )}
                    {owed(print) && bankAccount && (
                        <Suspense fallback={null}>
                            <QrBill
                                printId={print.id}
                                rappen={price}
                                account={bankAccount}
                                payer={print.billing_address}
                                admin={admin}
                            />
                        </Suspense>
                    )}
                </div>
            )}
        </>
    );
}

function QuoteAnswer({ print, rappen }: { print: Print; rappen: number }) {
    const t = useT();
    const { put, transform, processing, errors } = useForm({ accepted: true, price_rappen: rappen });

    function answer(accepted: boolean) {
        transform((values) => ({ ...values, accepted }));
        put(`/prints/${print.id}/quote`, { preserveScroll: true });
    }

    return (
        <div className="flex flex-col gap-4 rounded-md bg-teal-50 p-4 text-sm">
            <div>
                <p className="text-lg font-semibold">{t('Your quote: :price', { price: francs(rappen) })}</p>
                <p>{t('Nothing is printed until you accept the price.')}</p>
            </div>
            {errors.price_rappen && <p className="text-red-700">{errors.price_rappen}</p>}
            <div className="flex flex-wrap gap-3">
                <button type="button" disabled={processing} onClick={() => answer(true)} className={primaryButton}>
                    {t('Accept quote')}
                </button>
                <button type="button" disabled={processing} onClick={() => answer(false)} className={secondaryButton}>
                    {t('No, thanks')}
                </button>
            </div>
        </div>
    );
}

function ReviewForm({ print, deliveryFees }: { print: Print; deliveryFees: DeliveryFee[] }) {
    const t = useT();
    const values = priceValues(print, deliveryFees);

    return (
        <Form
            action={`/prints/${print.id}/review`}
            method="put"
            transform={(data) => ({ ...data, paid: data.paid === 'on' })}
            className="flex flex-col gap-4 border-t border-stone-200 pt-6"
        >
            {({ errors, processing }) => (
                <>
                    <h2 className="font-semibold">{t('Review')}</h2>
                    <Field label={t('Status')} error={errors.status}>
                        <select name="status" defaultValue={print.status} className={input}>
                            {(
                                [
                                    'submitted',
                                    'quoted',
                                    'accepted',
                                    'printing',
                                    'done',
                                    'collected',
                                    'declined',
                                ] as const
                            ).map((status) => (
                                <option key={status} value={status}>
                                    {t(statusLabel(print, status))}
                                </option>
                            ))}
                        </select>
                    </Field>
                    <Field
                        label={t(print.delivery_address ? 'Price without delivery (CHF)' : 'Final price (CHF)')}
                        error={errors.price}
                    >
                        <input
                            name="price"
                            type="number"
                            min={0}
                            step={0.05}
                            defaultValue={values.price}
                            className={input}
                        />
                        {print.estimate_rappen !== null && (
                            <span className="text-stone-600">
                                {t('Material is about :price. Add your work and time.', {
                                    price: francs(print.estimate_rappen),
                                })}
                            </span>
                        )}
                    </Field>
                    {print.delivery_address && (
                        <Field label={t('Delivery (CHF)')} error={errors.delivery}>
                            <input
                                name="delivery"
                                type="number"
                                min={0}
                                max={1000}
                                step={0.05}
                                defaultValue={values.delivery}
                                className={input}
                            />
                        </Field>
                    )}
                    {print.delivery_address && (
                        <Field label={t('Tracking number (optional)')} error={errors.tracking_code}>
                            <input
                                name="tracking_code"
                                pattern={trackingPattern}
                                title={t('The number on the parcel label, like 99.00.123456.12345678')}
                                placeholder="99.00.123456.12345678"
                                autoComplete="off"
                                defaultValue={print.tracking_code ?? ''}
                                className={input}
                            />
                        </Field>
                    )}
                    <Field label={t('Reason, if declined (the customer sees this)')} error={errors.reason}>
                        <textarea
                            name="reason"
                            rows={2}
                            maxLength={1000}
                            defaultValue={print.decline_reason ?? ''}
                            className={input}
                        />
                    </Field>
                    <label className="flex items-center gap-2 text-sm">
                        <input name="paid" type="checkbox" defaultChecked={print.paid_at !== null} />
                        {t('Paid')}
                    </label>
                    {errors.paid && <p className="text-sm text-red-700">{errors.paid}</p>}
                    <button disabled={processing} className={primaryButton}>
                        {t('Save')}
                    </button>
                </>
            )}
        </Form>
    );
}
