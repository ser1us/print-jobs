import { Link, router, usePoll } from '@inertiajs/react';
import { useRef, useState, type DragEvent } from 'react';
import { Field, input, primaryButton, PrinterSelect, Swatch } from '../../components/ui';
import { StockNote } from '../../components/StockNote';
import { useT, type Text } from '../../lang';
import AppLayout from '../../layouts/AppLayout';
import {
    francs,
    needsFilament,
    uniqueFilaments,
    type Print,
    type Printer,
    type PrintStatus,
    type Stock,
} from '../../types/print';

interface Column {
    status: PrintStatus;
    title: Text;
    /** Whether it's only for prints to post, or only for prints to pick up. */
    delivery?: boolean;
    next?: { status: PrintStatus; label: Text };
}

/** Columns in the same lane stand on top of each other, so that the board fits on a screen. */
const lanes: Column[][] = [
    [{ status: 'submitted', title: 'To review', next: { status: 'accepted', label: 'Approve' } }],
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
        { status: 'collected', delivery: false, title: 'Picked up' },
        { status: 'collected', delivery: true, title: 'Sent' },
    ],
    [{ status: 'declined', title: 'Declined', next: { status: 'submitted', label: 'Review again' } }],
];

function fits(column: Column, print: Print): boolean {
    return column.delivery === undefined || column.delivery === (print.delivery_address !== null);
}

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

interface Props {
    prints: Print[];
    drafts: Print[];
    printers: Printer[];
    stock?: Stock;
}

export default function Board({ prints, drafts, printers, stock }: Props) {
    const t = useT();
    const [moving, setMoving] = useState<{ id: number; status: PrintStatus } | null>(null);
    const [dragged, setDragged] = useState<number | null>(null);
    const [over, setOver] = useState<Text | null>(null);
    const [error, setError] = useState('');
    const [declining, setDeclining] = useState<Print | null>(null);
    const [reason, setReason] = useState('');
    const dialog = useRef<HTMLDialogElement>(null);
    const [pricing, setPricing] = useState<{ print: Print; status: PrintStatus } | null>(null);
    const [price, setPrice] = useState('');
    const priceDialog = useRef<HTMLDialogElement>(null);
    usePoll(30_000, { only: ['prints', 'stock'] });

    const held = prints.find((print) => print.id === dragged);
    const shown = prints.map((print) => (print.id === moving?.id ? { ...print, status: moving.status } : print));

    function move(id: number, status: PrintStatus, details: { reason?: string; price?: string } = {}) {
        setError('');
        setMoving({ id, status });
        router.put(
            `/prints/${id}/status`,
            { status, ...details },
            {
                preserveScroll: true,
                preserveState: true,
                only: ['prints'],
                onSuccess: () => router.reload({ only: ['stock'] }),
                onError: (errors) => setError(`${t('Print #:id', { id })}: ${Object.values(errors)[0]}`),
                onFinish: () => setMoving(null),
            },
        );
    }

    function drop(event: DragEvent, status: PrintStatus) {
        event.preventDefault();
        const print = prints.find((candidate) => candidate.id === dragged);
        setOver(null);
        setDragged(null);
        if (!print || print.status === status) return;
        moveOrAsk(print, status);
    }

    function moveOrAsk(print: Print, status: PrintStatus) {
        const undecided = print.status === 'submitted' || print.status === 'declined';
        if (status === 'declined') askToDecline(print);
        else if (status !== 'submitted' && (undecided || print.price_rappen === null)) askForPrice(print, status);
        else move(print.id, status);
    }

    function askForPrice(print: Print, status: PrintStatus) {
        setPricing({ print, status });
        setPrice(print.price_rappen === null ? '' : (print.price_rappen / 100).toFixed(2));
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
            {error && (
                <p role="alert" className="rounded-md bg-red-50 px-4 py-3 text-sm text-red-800">
                    {error}
                </p>
            )}
            <div className="flex min-h-80 gap-4 overflow-x-auto pb-4">
                {lanes.map((lane) => (
                    <div key={lane[0].title} className="flex min-w-56 flex-1 flex-col gap-4">
                        {lane.map((column) => {
                            const cards = shown.filter(
                                (print) => print.status === column.status && fits(column, print),
                            );
                            const closed = held !== undefined && !fits(column, held);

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
                                    onDrop={(event) => drop(event, column.status)}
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
                                            <Card print={print} stock={stock} />
                                            {column.status !== 'collected' && column.status !== 'declined' && (
                                                <PrinterSelect print={print} printers={printers} />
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
                ref={priceDialog}
                aria-labelledby="price-title"
                className="m-auto w-full max-w-md rounded-lg p-6 backdrop:bg-black/40"
            >
                <form
                    method="dialog"
                    onSubmit={() => pricing && move(pricing.print.id, pricing.status, { price })}
                    className="flex flex-col gap-4"
                >
                    <h2 id="price-title" className="font-semibold break-words">
                        {t('Final price for “:title”', { title: pricing?.print.title ?? '' })}
                    </h2>
                    <Field label={t('Final price (CHF)')}>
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
                    <p className="text-sm text-stone-600">
                        {pricing && pricing.print.estimate_rappen !== null
                            ? t('Material is about :price. Add your work and time.', {
                                  price: francs(pricing.print.estimate_rappen),
                              })
                            : t('There is no material estimate for this print.')}{' '}
                        {pricing?.print.delivery_address && `${t('Add the postage too.')} `}
                        {t('The customer sees this price and can pay it right away.')}
                    </p>
                    <div className="flex justify-end gap-3">
                        <button type="button" onClick={() => priceDialog.current?.close()} className={smallButton}>
                            {t('Cancel')}
                        </button>
                        <button className={primaryButton}>
                            {t(pricing?.status === 'accepted' ? 'Approve print' : 'Save and move')}
                        </button>
                    </div>
                </form>
            </dialog>
        </AppLayout>
    );
}

function Card({ print, stock }: { print: Print; stock?: Stock }) {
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
            {print.filaments && (
                <ul className="flex flex-col gap-1.5">
                    {uniqueFilaments(print).map((filament) => (
                        <li key={filament.id} className="flex items-start gap-2">
                            <Swatch colors={filament.colors} />
                            <span className="min-w-0 break-words">
                                {filament.name}
                                {filament.grams > 0 && (
                                    <span className="text-stone-600"> · {Math.ceil(filament.grams)} g</span>
                                )}
                                {needsFilament(print) && <StockNote filament={filament} stock={stock} />}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
            {print.delivery_address && (
                <p className="break-words">
                    {t('Send to :town', { town: `${print.delivery_address.zip} ${print.delivery_address.city}` })}
                </p>
            )}
            {!!print.comments_count && (
                <p className="text-teal-800">{t('Comments: :count', { count: print.comments_count })}</p>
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
                {final && (
                    <span className={print.paid_at ? 'text-emerald-800' : 'text-amber-800'}>
                        {t(print.paid_at ? 'Paid' : 'Not paid')}
                    </span>
                )}
            </p>
        </>
    );
}
