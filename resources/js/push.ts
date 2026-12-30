import { router } from '@inertiajs/react';

export interface PushSettings {
    key: string;
    endpoints: string[];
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

export async function currentEndpoint(): Promise<string | null> {
    if (!pushSupported) return null;
    const registration = await navigator.serviceWorker.getRegistration('/');

    return (await registration?.pushManager.getSubscription())?.endpoint ?? null;
}

export async function turnOnPush(key: string): Promise<'on' | 'denied' | 'dismissed'> {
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
