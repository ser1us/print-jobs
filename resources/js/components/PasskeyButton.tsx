import { usePage } from '@inertiajs/react';
import { useState } from 'react';
import { useT, type Text } from '../lang';
import { failureOf, passkeysSupported, type PasskeyFailure } from '../passkeys';

const messages: Record<PasskeyFailure, Text | null> = {
    cancelled: null,
    duplicate: 'This device already has a passkey for your account.',
    failed: 'Something went wrong with the passkey. Please try again.',
};

export function PasskeyButton({ label, action }: { label: Text; action: () => Promise<void> }) {
    const t = useT();
    const { errors } = usePage().props;
    const [busy, setBusy] = useState(false);
    const [failure, setFailure] = useState<PasskeyFailure | null>(null);

    if (!passkeysSupported) return null;

    async function run() {
        setBusy(true);
        setFailure(null);
        try {
            await action();
        } catch (error) {
            setFailure(failureOf(error));
        } finally {
            setBusy(false);
        }
    }

    const message = failure && messages[failure];
    const problem = message ? t(message) : errors.passkey;

    return (
        <div className="flex flex-col gap-1.5">
            <button
                type="button"
                disabled={busy}
                onClick={() => void run()}
                className="cursor-pointer rounded-md border border-stone-300 bg-white px-4 py-2 text-sm font-medium hover:bg-stone-100 disabled:cursor-default disabled:opacity-50"
            >
                {t(label)}
            </button>
            {problem && (
                <p role="alert" className="text-sm text-red-700">
                    {problem}
                </p>
            )}
        </div>
    );
}
