import { router } from '@inertiajs/react';
import { useState } from 'react';
import { useLocale, useT } from '../lang';
import { francs, type Debt } from '../types/print';

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100 disabled:cursor-default disabled:opacity-50';

interface DebtsProps {
    debts: Debt[];
    disabled: boolean;
    onPaid: (printId: number) => void;
}

export function Debts({ debts, disabled, onPaid }: DebtsProps) {
    const t = useT();
    const locale = useLocale();
    const [busy, setBusy] = useState(false);
    const [copied, setCopied] = useState<number | null>(null);
    const [reminded, setReminded] = useState<number | null>(null);
    const [error, setError] = useState('');
    if (debts.length === 0) return null;

    const total = debts.reduce((sum, debt) => sum + debt.rappen, 0);
    const day = (time: string) => new Date(time).toLocaleDateString(locale === 'de' ? 'de-CH' : 'en-GB');

    function remind(debt: Debt) {
        setError('');
        router.post(
            `/people/${debt.user_id}/payment-reminder`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onStart: () => setBusy(true),
                onSuccess: () => setReminded(debt.user_id),
                onError: (errors) => setError(Object.values(errors)[0]),
                onFinish: () => setBusy(false),
            },
        );
    }

    async function copy(debt: Debt) {
        try {
            await navigator.clipboard.writeText(debt.message);
            setCopied(debt.user_id);
        } catch {
            prompt(t('Copy this message:'), debt.message);
        }
    }

    return (
        <details className="rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm">
            <summary className="cursor-pointer font-semibold">
                {t('Finished but not paid: :price', { price: francs(total) })}
            </summary>
            {error && (
                <p role="alert" className="mt-3 text-red-700">
                    {error}
                </p>
            )}
            <ul className="mt-3 flex flex-col gap-3">
                {debts.map((debt) => (
                    <li key={debt.user_id} className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                        <span className="min-w-0 break-words">
                            <span className="font-medium">{debt.name}</span> · {francs(debt.rappen)}
                            {debt.reminded_at && (
                                <span className="text-stone-600">
                                    {' '}
                                    · {t('reminded on :date', { date: day(debt.reminded_at) })}
                                </span>
                            )}
                            <span className="mt-1 flex flex-col gap-1">
                                {debt.prints.map((print) => (
                                    <span key={print.id} className="flex flex-wrap items-center gap-2 text-stone-600">
                                        {print.title} #{print.id} · {francs(print.rappen)}
                                        <button
                                            type="button"
                                            disabled={disabled}
                                            onClick={() => onPaid(print.id)}
                                            className={smallButton}
                                        >
                                            {t('Confirm payment')}
                                        </button>
                                    </span>
                                ))}
                            </span>
                        </span>
                        <span className="flex flex-wrap gap-2">
                            {debt.notifiable && (
                                <button
                                    type="button"
                                    disabled={busy || reminded === debt.user_id}
                                    onClick={() => remind(debt)}
                                    className={smallButton}
                                >
                                    {t(reminded === debt.user_id ? 'Reminder sent' : 'Send reminder')}
                                </button>
                            )}
                            <button type="button" onClick={() => copy(debt)} className={smallButton}>
                                {t(copied === debt.user_id ? 'Copied' : 'Copy message')}
                            </button>
                        </span>
                    </li>
                ))}
            </ul>
        </details>
    );
}
