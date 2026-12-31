import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { Text } from './lang';

export interface PushSettings {
    key: string;
    endpoints: string[];
    /** Whether the user doesn't want to be asked about notifications. */
    declined: boolean;
}

export const pushSupported =
    typeof window !== 'undefined' &&
    'serviceWorker' in navigator &&
    'PushManager' in window &&
    'Notification' in window;

/** iPhones and iPads only allow notifications for apps on the Home Screen. */
export const needsHomeScreen =
    typeof navigator !== 'undefined' && !pushSupported && /iPhone|iPad|Macintosh/.test(navigator.userAgent)
        ? navigator.maxTouchPoints > 1
        : false;

/** Whether the browser wouldn't even ask for permission anymore. */
export function pushBlocked(): boolean {
    return pushSupported && Notification.permission === 'denied';
}

export async function currentEndpoint(): Promise<string | null> {
    if (!pushSupported) return null;
    const registration = await navigator.serviceWorker.getRegistration('/');

    return (await registration?.pushManager.getSubscription())?.endpoint ?? null;
}

type PushResult = 'on' | 'denied' | 'dismissed';

async function turnOnPush(key: string): Promise<PushResult> {
    const permission = await Notification.requestPermission();
    if (permission !== 'granted') return permission === 'denied' ? 'denied' : 'dismissed';

    await navigator.serviceWorker.register('/sw.js');
    const { pushManager } = await navigator.serviceWorker.ready;
    // An old subscription may be tied to a key that the server no longer has.
    await (await pushManager.getSubscription())?.unsubscribe();
    const subscription = await pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
    const { endpoint, keys } = subscription.toJSON();
    await new Promise<void>((resolve, reject) => {
        router.post(
            '/push-subscriptions',
            { endpoint: endpoint!, p256dh: keys!.p256dh, auth: keys!.auth },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => resolve(),
                onError: (errors) => reject(new Error(Object.values(errors)[0])),
                onFinish: () => resolve(),
            },
        );
    });

    return 'on';
}

export function turnOffPush(endpoint: string) {
    router.delete('/push-subscriptions', { data: { endpoint }, preserveScroll: true, preserveState: true });
}

/** Tells whether notifications are on in this browser. The endpoint is undefined until that's known. */
export function usePush(settings: PushSettings) {
    const [endpoint, setEndpoint] = useState<string | null>();
    const [busy, setBusy] = useState(false);
    const [problem, setProblem] = useState<Text | null>(null);

    useEffect(() => {
        currentEndpoint().then(setEndpoint, () => setEndpoint(null));
    }, [settings.endpoints.length]);

    async function turnOn(): Promise<PushResult | 'failed'> {
        setBusy(true);
        setProblem(null);
        try {
            const result = await turnOnPush(settings.key);
            if (result === 'denied') {
                setProblem('Notifications are blocked. Allow them for this site in your browser settings.');
            }
            setEndpoint(await currentEndpoint());

            return result;
        } catch {
            setProblem("Notifications couldn't be turned on. Please try again.");

            return 'failed';
        } finally {
            setBusy(false);
        }
    }

    return { endpoint, on: !!endpoint && settings.endpoints.includes(endpoint), busy, problem, turnOn };
}
