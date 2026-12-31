import { Link, router } from '@inertiajs/react';
import { Rich, useT } from '../lang';
import { needsHomeScreen, pushBlocked, pushSupported, usePush, type PushSettings } from '../push';
import { primaryButton, secondaryButton } from './ui';

/** Offers notifications until they're on in this browser, or the user doesn't want them. */
export function PushBanner({ settings }: { settings: PushSettings }) {
    const t = useT();
    const { endpoint, on, busy, problem, turnOn } = usePush(settings);

    if (endpoint === undefined || on || (!pushSupported && !needsHomeScreen)) return null;
    // Someone who just blocked them still sees how to undo that...
    if (!problem && (settings.declined || pushBlocked())) return null;

    function decline() {
        router.delete('/push-offer', { preserveScroll: true, preserveState: true });
    }

    async function accept() {
        const result = await turnOn();
        if (result === 'denied' || result === 'dismissed') decline();
    }

    return (
        <section
            aria-label={t('Notifications')}
            className="flex flex-wrap items-center justify-between gap-4 rounded-md bg-teal-50 p-4 text-sm text-teal-950"
        >
            <div className="flex min-w-0 flex-1 basis-72 flex-col gap-1">
                <h2 className="font-semibold">{t('Do you want notifications?')}</h2>
                {problem ? (
                    <p role="alert">{t(problem)}</p>
                ) : (
                    <p>
                        {t(
                            needsHomeScreen
                                ? 'For notifications on an iPhone or iPad, tap Share, then “Add to Home Screen”, and open it from there.'
                                : 'Hear about comments and news on prints, even when this page is closed.',
                        )}
                    </p>
                )}
                <p>
                    <Rich
                        text="You can change this at any time in :link."
                        values={{
                            link: (
                                <Link href="/account#notifications" className="underline">
                                    {t('your account')}
                                </Link>
                            ),
                        }}
                    />
                </p>
            </div>
            {!settings.declined && (
                <div className="flex flex-wrap gap-3">
                    {!needsHomeScreen && (
                        <button type="button" disabled={busy} onClick={accept} className={primaryButton}>
                            {t('Turn on')}
                        </button>
                    )}
                    <button type="button" disabled={busy} onClick={decline} className={secondaryButton}>
                        {t('No thanks')}
                    </button>
                </div>
            )}
        </section>
    );
}
