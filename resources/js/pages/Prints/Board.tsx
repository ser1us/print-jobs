import { Link, router, usePoll } from '@inertiajs/react';
import { useRef, useState, type DragEvent } from 'react';
import { Field, input, NeededBy, primaryButton, PrinterSelect, Swatch } from '../../components/ui';
import { Debts } from '../../components/Debts';
import { UnreadComments } from '../../components/UnreadComments';
import { PushBanner } from '../../components/PushBanner';
import { StockNote } from '../../components/StockNote';
import { useT, type Text } from '../../lang';
import { trackingUrl } from '../../components/Tracking';
import AppLayout from '../../layouts/AppLayout';
import type { PushSettings } from '../../push';
import {
    francs,
    needsFilament,
    onlyColors,
    priceValues,
    trackingPattern,
    uniqueFilaments,
    type Debt,
    type DeliveryFee,
    type PaidYear,
    type Print,
    type Printer,
    type PrintStatus,
    type Stock,
    type UnreadComment,
} from '../../types/print';

interface Column {
    status: PrintStatus;
    title: Text;
    /** Whether it's only for prints to post, or only for prints to pick up. */
    delivery?: boolean;
    /** Prints that are handed over stay in their column until somebody confirms the payment. */
    paid?: boolean;
    next?: { status: PrintStatus; label: Text };
}

/** Columns in the same lane stand on top of each other, so that the board fits on a screen. */
const lanes: Column[][] = [
    [
        { status: 'submitted', title: 'To review', next: { status: 'accepted', label: 'Approve' } },
        { status: 'quoted', title: 'Quote sent', next: { status: 'accepted', label: 'Accepted in person' } },
        { status: 'declined', title: 'Declined', next: { status: 'submitted', label: 'Review again' } },
    ],
    [{ status: 'accepted', title: 'To print', next: { status: 'printing', label: 'Start printing' } }],
    [{ status: 'printing', title: 'Printing', next: { status: 'done', label: 'Finished' } }],
    [
        {
            status: 'done',
            delivery: false,
            title: 'Ready for pickup',
            next: { status: 'collected', label: 'Picked up' },
        },
        { status: 'done', delivery: true, title: 'Ready to send', next: { status: 'collected', label: 'Sent' } },
    ],
    [
        { status: 'collected', delivery: false, paid: false, title: 'Picked up' },
        { status: 'collected', delivery: true, paid: false, title: 'Sent' },
    ],
    [{ status: 'collected', paid: true, title: 'Paid' }],
];

function rightKind(column: Column, print: Print): boolean {
    return column.delivery === undefined || column.delivery === (print.delivery_address !== null);
}

function belongs(column: Column, print: Print): boolean {
    return (
        column.status === print.status &&
        rightKind(column, print) &&
        (column.paid === undefined || column.paid === (print.paid_at !== null))
    );
}

/** Only prints that are handed over, or already paid, can go straight to the paid ones. */
function accepts(column: Column, print: Print): boolean {
    if (column.status === 'quoted' && print.paid_at) return false;

    return rightKind(column, print) && (!column.paid || print.status === 'collected' || print.paid_at !== null);
}

function canConfirm(print: Print): boolean {
    return (
        print.status !== 'submitted' &&
        print.status !== 'quoted' &&
        print.status !== 'declined' &&
        print.price_rappen !== null &&
        print.paid_at === null &&
        // A free print has nothing to pay, so there is only something to confirm at the end.
        (print.price_rappen > 0 || print.status === 'collected')
    );
}

/** Whether approving the print sends its price to the customer first. The server decides the same. */
function becomesQuote(print: Print, status: PrintStatus, rappen: number): boolean {
    const accepted = print.quote_accepted_rappen !== null && rappen <= print.quote_accepted_rappen;

    return status === 'quoted' || (print.quote_requested && !accepted);
}

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

interface Props {
    prints: Print[];
    drafts: Print[];
    printers: Printer[];
    deliveryFees: DeliveryFee[];
    unread: UnreadComment[];
    debts: Debt[];
    paid: PaidYear;
    push: PushSettings;
    stock?: Stock;
}

export default function Board({ prints, drafts, printers, deliveryFees, unread, debts, paid, push, stock }: Props) {
    const t = useT();
    const [moving, setMoving] = useState<{ id: number; change: Partial<Print> } | null>(null);
    const [dragged, setDragged] = useState<number | null>(null);
    const [over, setOver] = useState<Text | null>(null);
    const [error, setError] = useState('');
    const [declining, setDeclining] = useState<Print | null>(null);
    const [reason, setReason] = useState('');
    const dialog = useRef<HTMLDialogElement>(null);
    const [pricing, setPricing] = useState<{ print: Print; status: PrintStatus } | null>(null);
    const [price, setPrice] = useState('');
    const [delivery, setDelivery] = useState('');
    const priceDialog = useRef<HTMLDialogElement>(null);
    const [sending, setSending] = useState<Print | null>(null);
    const [trackingCode, setTrackingCode] = useState('');
    const sendDialog = useRef<HTMLDialogElement>(null);
    usePoll(30_000, { only: ['prints', 'stock', 'unread', 'debts', 'paid', 'auth'] });

    const together = Math.round((Number(price) + (pricing?.print.delivery_address ? Number(delivery) : 0)) * 100);
    const asksCustomer = pricing !== null && becomesQuote(pricing.print, pricing.status, together);
    const held = prints.find((print) => print.id === dragged);
    const shown = prints.map((print) => (print.id === moving?.id ? { ...print, ...moving.change } : print));

    function move(
        id: number,
        status: PrintStatus,
        details: { reason?: string; price?: string; delivery?: string; tracking_code?: string } = {},
    ) {
        setError('');
        setMoving({ id, change: { status } });
        router.put(
            `/prints/${id}/status`,
            { status, ...details },
            {
                preserveScroll: true,
                preserveState: true,
                only: ['prints', 'debts', 'paid'],
                onSuccess: () => router.reload({ only: ['stock'] }),
                onError: (errors) => setError(`${t('Print #:id', { id })}: ${Object.values(errors)[0]}`),
                onFinish: () => setMoving(null),
            },
        );
    }

    function setPaid(id: number, isPaid: boolean) {
        setError('');
        setMoving({ id, change: { paid_at: isPaid ? new Date().toISOString() : null } });
        const options = {
            preserveScroll: true,
            preserveState: true,
            only: ['prints', 'debts', 'paid'],
            onError: (errors: Record<string, string>) =>
                setError(`${t('Print #:id', { id })}: ${Object.values(errors)[0]}`),
            onFinish: () => setMoving(null),
        };
        if (isPaid) router.put(`/prints/${id}/payment`, {}, options);
        else router.delete(`/prints/${id}/payment`, options);
    }

    function drop(event: DragEvent, column: Column) {
        event.preventDefault();
        const print = prints.find((candidate) => candidate.id === dragged);
        setOver(null);
        setDragged(null);
        if (!print || belongs(column, print) || !accepts(column, print)) return;
        if (print.status === 'collected' && column.status === 'collected') setPaid(print.id, column.paid === true);
        else moveOrAsk(print, column.status);
    }

    function moveOrAsk(print: Print, status: PrintStatus) {
        const undecided = print.status === 'submitted' || print.status === 'declined';
        if (status === 'declined') askToDecline(print);
        else if (status !== 'submitted' && (undecided || print.price_rappen === null)) askForPrice(print, status);
        else if (status === 'collected' && print.delivery_address && !print.tracking_code) askForTracking(print);
        else move(print.id, status);
    }

    function askForTracking(print: Print) {
        setSending(print);
        setTrackingCode('');
        sendDialog.current?.showModal();
    }

    function askForPrice(print: Print, status: PrintStatus) {
        setPricing({ print, status });
        const values = priceValues(print, deliveryFees);
        setPrice(values.price);
        setDelivery(values.delivery);
        priceDialog.current?.showModal();
    }

    function askToDecline(print: Print) {
        setDeclining(print);
        setReason('');
        dialog.current?.showModal();
    }

    return (
        <AppLayout title={t('Print board')} wide>
            <div className="flex items-center justify-between gap-4">
                <h1 className="text-2xl font-semibold">{t('Print board')}</h1>
                <Link href="/prints/create" className={primaryButton}>
                    {t('New print')}
                </Link>
            </div>
            {printers.length === 0 && (
                <p className="rounded-md bg-amber-50 px-4 py-3 text-sm text-amber-950">
                    {t('No printers yet.')}{' '}
                    <Link href="/printers" className="underline">
                        {t('Add printer')}
                    </Link>
                </p>
            )}
            <PushBanner settings={push} />
            <UnreadComments unread={unread} />
            <Debts debts={debts} disabled={moving !== null} onPaid={(id) => setPaid(id, true)} />
            {error && (
                <p role="alert" className="rounded-md bg-red-50 px-4 py-3 text-sm text-red-800">
                    {error}
                </p>
            )}
            <div className="flex min-h-80 gap-4 overflow-x-auto pb-4">
                {lanes.map((lane) => (
                    <div key={lane[0].title} className="flex min-w-48 flex-1 flex-col gap-4">
                        {lane.map((column) => {
                            const cards = shown.filter((print) => belongs(column, print));
                            const closed = held !== undefined && !accepts(column, held);

                            return (
                                <section
                                    key={column.title}
                                    aria-label={t(column.title)}
                                    onDragOver={(event) => {
                                        if (closed) return;
                                        event.preventDefault();
                                        setOver(column.title);
                                    }}
                                    onDragLeave={(event) => {
                                        if (!event.currentTarget.contains(event.relatedTarget as Node | null))
                                            setOver(null);
                                    }}
                                    onDrop={(event) => drop(event, column)}
                                    className={`flex min-h-40 shrink-0 grow flex-col gap-3 rounded-lg p-3 ${
                                        over === column.title && dragged !== null
                                            ? 'bg-teal-100 outline-2 outline-teal-700'
                                            : 'bg-stone-200/60'
                                    } ${closed ? 'opacity-40' : ''}`}
                                >
                                    <h2 className="flex justify-between text-sm font-semibold">
                                        {t(column.title)}
                                        <span className="font-normal text-stone-600 tabular-nums">{cards.length}</span>
                                    </h2>
                                    {column.paid && (
                                        <div className="flex items-center justify-between gap-2 text-sm">
                                            <select
                                                aria-label={t('Year')}
                                                value={paid.year}
                                                onChange={(event) =>
                                                    router.get(
                                                        '/',
                                                        { year: event.target.value },
                                                        {
                                                            only: ['prints', 'paid'],
                                                            preserveState: true,
                                                            preserveScroll: true,
                                                            replace: true,
                                                        },
                                                    )
                                                }
                                                className="rounded-md border border-stone-300 bg-white px-2 py-1 text-xs"
                                            >
                                                {paid.years.map((year) => (
                                                    <option key={year}>{year}</option>
                                                ))}
                                            </select>
                                            <span className="tabular-nums">{francs(paid.rappen)}</span>
                                        </div>
                                    )}
                                    {cards.map((print) => (
                                        <article
                                            key={print.id}
                                            draggable={moving === null}
                                            onDragStart={(event) => {
                                                event.dataTransfer.effectAllowed = 'move';
                                                event.dataTransfer.setData('text/plain', String(print.id));
                                                setDragged(print.id);
                                            }}
                                            onDragEnd={() => {
                                                setDragged(null);
                                                setOver(null);
                                            }}
                                            className={`flex cursor-grab flex-col gap-3 rounded-md border border-stone-200 bg-white p-3 text-sm ${
                                                dragged === print.id || moving?.id === print.id ? 'opacity-50' : ''
                                            }`}
                                        >
                                            <Card
                                                print={print}
                                                stock={stock}
                                                unread={
                                                    unread.filter((comment) => comment.print_id === print.id).length
                                                }
                                            />
                                            {column.status !== 'collected' && column.status !== 'declined' && (
                                                <PrinterSelect print={print} printers={printers} stock={stock} />
                                            )}
                                            <div className="flex flex-wrap gap-2">
                                                {column.next && (
                                                    <button
                                                        type="button"
                                                        disabled={moving !== null}
                                                        onClick={() => moveOrAsk(print, column.next!.status)}
                                                        className={smallButton}
                                                    >
                                                        {t(column.next.label)}
                                                    </button>
                                                )}
                                                {canConfirm(print) && (
                                                    <button
                                                        type="button"
                                                        disabled={moving !== null}
                                                        onClick={() => setPaid(print.id, true)}
                                                        className={`${smallButton} text-emerald-800`}
                                                    >
                                                        {t('Confirm payment')}
                                                    </button>
                                                )}
                                                {column.paid && (
                                                    <button
                                                        type="button"
                                                        disabled={moving !== null}
                                                        onClick={() => setPaid(print.id, false)}
                                                        className={smallButton}
                                                    >
                                                        {t('Not paid after all')}
                                                    </button>
                                                )}
                                                {column.status === 'submitted' && (
                                                    <button
                                                        type="button"
                                                        disabled={moving !== null}
                                                        onClick={() => askToDecline(print)}
                                                        className={`${smallButton} text-red-700`}
                                                    >
                                                        {t('Decline')}
                                                    </button>
                                                )}
                                                <Link
                                                    href={`/prints/${print.id}`}
                                                    draggable={false}
                                                    aria-label={t('Details for :title', { title: print.title })}
                                                    className={smallButton}
                                                >
                                                    {t('Details')}
                                                </Link>
                                            </div>
                                        </article>
                                    ))}
                                </section>
                            );
                        })}
                    </div>
                ))}
            </div>
            {drafts.length > 0 && (
                <section className="flex flex-col gap-2 text-sm">
                    <h2 className="font-semibold">{t('Your unsent drafts')}</h2>
                    {drafts.map((draft) => (
                        <Link key={draft.id} href={`/prints/${draft.id}`} className="text-teal-800 underline">
                            {draft.title}
                        </Link>
                    ))}
                </section>
            )}
            <dialog
                ref={dialog}
                aria-labelledby="decline-title"
                className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
            >
                <form
                    method="dialog"
                    onSubmit={() => declining && move(declining.id, 'declined', { reason })}
                    className="flex flex-col gap-4"
                >
                    <h2 id="decline-title" className="font-semibold break-words">
                        {t('Decline “:title”?', { title: declining?.title ?? '' })}
                    </h2>
                    <label className="flex flex-col gap-1.5 text-sm">
                        {t('Reason (optional, the customer sees this)')}
                        <textarea
                            rows={3}
                            maxLength={1000}
                            value={reason}
                            onChange={(event) => setReason(event.target.value)}
                            className={input}
                        />
                    </label>
                    <div className="flex justify-end gap-3">
                        <button type="button" onClick={() => dialog.current?.close()} className={smallButton}>
                            {t('Cancel')}
                        </button>
                        <button className={primaryButton}>{t('Decline print')}</button>
                    </div>
                </form>
            </dialog>
            <dialog
                ref={sendDialog}
                aria-labelledby="send-title"
                className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
            >
                <form
                    method="dialog"
                    onSubmit={() =>
                        sending && move(sending.id, 'collected', trackingCode ? { tracking_code: trackingCode } : {})
                    }
                    className="flex flex-col gap-4"
                >
                    <h2 id="send-title" className="font-semibold break-words">
                        {t('“:title” is sent', { title: sending?.title ?? '' })}
                    </h2>
                    <Field label={t('Tracking number (optional)')}>
                        <input
                            pattern={trackingPattern}
                            title={t('The number on the parcel label, like 99.00.123456.12345678')}
                            placeholder="99.00.123456.12345678"
                            autoComplete="off"
                            value={trackingCode}
                            onChange={(event) => setTrackingCode(event.target.value)}
                            className={input}
                        />
                    </Field>
                    <p className="text-sm text-stone-600">
                        {t('The customer can then follow the parcel. You can also add the number later.')}
                    </p>
                    <div className="flex justify-end gap-3">
                        <button type="button" onClick={() => sendDialog.current?.close()} className={smallButton}>
                            {t('Cancel')}
                        </button>
                        <button className={primaryButton}>{t('Save and move')}</button>
                    </div>
                </form>
            </dialog>
            <dialog
                ref={priceDialog}
                aria-labelledby="price-title"
                className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
            >
                <form
                    method="dialog"
                    onSubmit={() =>
                        pricing &&
                        move(
                            pricing.print.id,
                            pricing.status,
                            pricing.print.delivery_address ? { price, delivery } : { price },
                        )
                    }
                    className="flex flex-col gap-4"
                >
                    <h2 id="price-title" className="font-semibold break-words">
                        {t('Final price for “:title”', { title: pricing?.print.title ?? '' })}
                    </h2>
                    <Field
                        label={t(
                            pricing?.print.delivery_address ? 'Price without delivery (CHF)' : 'Final price (CHF)',
                        )}
                    >
                        <input
                            type="number"
                            min={0}
                            max={10000}
                            step={0.05}
                            required
                            value={price}
                            onChange={(event) => setPrice(event.target.value)}
                            className={input}
                        />
                    </Field>
                    {pricing?.print.delivery_address && (
                        <>
                            <Field label={t('Delivery (CHF)')}>
                                <input
                                    type="number"
                                    min={0}
                                    max={1000}
                                    step={0.05}
                                    required
                                    value={delivery}
                                    onChange={(event) => setDelivery(event.target.value)}
                                    className={input}
                                />
                            </Field>
                            <p className="text-sm">
                                <strong>
                                    {t('Together :price', {
                                        price: francs(together),
                                    })}
                                </strong>{' '}
                                <span className="text-stone-600">
                                    {t('Sending several prints in one parcel? Then enter 0 for the others.')}
                                </span>
                            </p>
                        </>
                    )}
                    <p className="text-sm text-stone-600">
                        {pricing && pricing.print.estimate_rappen !== null
                            ? t('Material is about :price. Add your work and time.', {
                                  price: francs(pricing.print.estimate_rappen),
                              })
                            : t('There is no material estimate for this print.')}{' '}
                        {t(
                            asksCustomer
                                ? 'The customer has to accept this price before you print.'
                                : 'The customer sees this price now and can pay once the print is done.',
                        )}
                    </p>
                    <div className="flex justify-end gap-3">
                        <button type="button" onClick={() => priceDialog.current?.close()} className={smallButton}>
                            {t('Cancel')}
                        </button>
                        <button className={primaryButton}>
                            {t(
                                asksCustomer
                                    ? 'Send quote'
                                    : pricing?.status === 'accepted'
                                      ? 'Approve print'
                                      : 'Save and move',
                            )}
                        </button>
                    </div>
                </form>
            </dialog>
        </AppLayout>
    );
}

function Card({ print, stock, unread }: { print: Print; stock?: Stock; unread: number }) {
    const t = useT();
    const price = print.price_rappen ?? print.estimate_rappen;
    const final = print.price_rappen !== null && print.status !== 'submitted';

    return (
        <>
            <div>
                <Link
                    href={`/prints/${print.id}`}
                    draggable={false}
                    className="font-medium break-words hover:underline"
                >
                    {print.title}
                </Link>
                <p className="break-words text-stone-600">
                    #{print.id} · {print.user?.name}
                </p>
            </div>
            {onlyColors(print) && (
                <p className="flex flex-wrap items-center gap-2 font-medium text-teal-800">
                    {print.color_wishes?.map((color, index) => (
                        <Swatch key={index} colors={[color]} />
                    ))}
                    {t('Wants this colour. Check the filament.')}
                </p>
            )}
            {print.filaments && (
                <ul className="flex flex-col gap-1.5">
                    {uniqueFilaments(print.filaments).map((filament) => (
                        <li key={filament.id} className="flex items-start gap-2">
                            <Swatch colors={filament.colors} />
                            <span className="min-w-0 break-words">
                                {filament.name}
                                {onlyColors(print) && ` (${filament.material})`}
                                {filament.grams > 0 && (
                                    <span className="text-stone-600"> · {Math.ceil(filament.grams)} g</span>
                                )}
                                {needsFilament(print) && <StockNote filament={filament} stock={stock} />}
                            </span>
                        </li>
                    ))}
                    {print.status !== 'collected' && print.status !== 'declined' && (
                        <li>
                            <Link
                                href={`/prints/${print.id}#filament`}
                                draggable={false}
                                className="text-teal-800 underline"
                            >
                                {t('Change filament')}
                            </Link>
                        </li>
                    )}
                </ul>
            )}
            {print.needed_by && (
                <p>
                    <NeededBy print={print} />
                </p>
            )}
            {print.status === 'submitted' && print.quote_requested && (
                <p className="font-medium text-teal-800">{t('Wants a quote first')}</p>
            )}
            {print.quote_declined && <p className="text-red-700">{t('Turned down by the customer')}</p>}
            {print.delivery_address && (
                <p className="break-words">
                    {t('Send to :town', { town: `${print.delivery_address.zip} ${print.delivery_address.city}` })}
                </p>
            )}
            {print.tracking_code && (
                <a
                    href={trackingUrl(print.tracking_code)}
                    target="_blank"
                    rel="noreferrer"
                    draggable={false}
                    className="self-start text-teal-800 underline"
                >
                    {t('Track with Swiss Post')}
                </a>
            )}
            {!!print.comments_count && (
                <p className="text-teal-800">
                    {t('Comments: :count', { count: print.comments_count })}
                    {unread > 0 && <strong> · {t('Unread: :count', { count: unread })}</strong>}
                </p>
            )}
            {print.quantity > 1 && <p>{t(':count copies', { count: print.quantity })}</p>}
            {print.decline_reason && <p className="break-words text-red-700">{print.decline_reason}</p>}
            {print.notes && <p className="line-clamp-2 break-words text-stone-600">“{print.notes}”</p>}
            <p className="flex justify-between gap-2 tabular-nums">
                <span>
                    {price === null
                        ? t('No price yet')
                        : final
                          ? francs(price)
                          : t('about :price material', { price: francs(price) })}
                </span>
                {final && print.status !== 'quoted' && (
                    <span className={print.paid_at ? 'text-emerald-800' : 'text-amber-800'}>
                        {t(print.paid_at ? 'Paid' : 'Not paid')}
                    </span>
                )}
            </p>
        </>
    );
}
