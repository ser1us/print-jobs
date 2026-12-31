import { useT } from '../lang';
import { needsHomeScreen, pushSupported, turnOffPush, usePush, type PushSettings } from '../push';
import { secondaryButton } from './ui';

/** Turns notifications on or off in this browser. */
export function PushToggle({ settings }: { settings: PushSettings }) {
    const t = useT();
    const { endpoint, on, busy, problem, turnOn } = usePush(settings);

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
        return <p className="text-sm text-stone-600">{t("This browser can't show notifications.")}</p>;
    }
    if (endpoint === undefined) return null;

    return (
        <div className="flex flex-col gap-2 text-sm">
            {on ? (
                <>
                    <p>{t('Notifications are on in this browser.')}</p>
                    <button
                        type="button"
                        onClick={() => endpoint && turnOffPush(endpoint)}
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
