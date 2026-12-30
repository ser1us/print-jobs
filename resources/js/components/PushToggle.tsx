import { useEffect, useState } from 'react';
import { useT, type Text } from '../lang';
import { currentEndpoint, needsHomeScreen, pushSupported, turnOffPush, turnOnPush, type PushSettings } from '../push';
import { secondaryButton } from './ui';

/** Turns notifications on or off in this browser. With `offer`, it's only there while they're off. */
export function PushToggle({ settings, offer = false }: { settings: PushSettings; offer?: boolean }) {
    const t = useT();
    const [endpoint, setEndpoint] = useState<string | null>();
    const [busy, setBusy] = useState(false);
    const [problem, setProblem] = useState<Text | null>(null);

    useEffect(() => {
        currentEndpoint().then(setEndpoint, () => setEndpoint(null));
    }, [settings.endpoints.length]);

    if (needsHomeScreen) {
        return (
            <p className="text-sm text-stone-600">
                {t(
                    'For notifications on an iPhone or iPad, tap Share, then “Add to Home Screen”, and open it from there.',
                )}
            </p>
        );
    }
    if (!pushSupported) {
        return offer ? null : <p className="text-sm text-stone-600">{t("This browser can't show notifications.")}</p>;
    }
    if (endpoint === undefined) return null;

    const on = endpoint !== null && settings.endpoints.includes(endpoint);
    if (on && offer) return null;

    async function turnOn() {
        setBusy(true);
        setProblem(null);
        try {
            const result = await turnOnPush(settings.key);
            if (result === 'denied') {
                setProblem('Notifications are blocked. Allow them for this site in your browser settings.');
            }
            setEndpoint(await currentEndpoint());
        } catch {
            setProblem("Notifications couldn't be turned on. Please try again.");
        }
        setBusy(false);
    }

    return (
        <div className="flex flex-col gap-2 text-sm">
            {on ? (
                <>
                    <p>{t('Notifications are on in this browser.')}</p>
                    <button
                        type="button"
                        onClick={() => turnOffPush(endpoint)}
                        className={`${secondaryButton} self-start`}
                    >
                        {t('Turn off')}
                    </button>
                </>
            ) : (
                <button type="button" disabled={busy} onClick={turnOn} className={`${secondaryButton} self-start`}>
                    {t('Notify me in this browser')}
                </button>
            )}
            {problem && (
                <p role="alert" className="text-red-700">
                    {t(problem)}
                </p>
            )}
        </div>
    );
}
