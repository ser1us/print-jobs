import { router } from '@inertiajs/react';

export const passkeysSupported =
    typeof PublicKeyCredential !== 'undefined' && 'parseRequestOptionsFromJSON' in PublicKeyCredential;

export type PasskeyFailure = 'cancelled' | 'duplicate' | 'failed';

/** Creates a passkey on this device and saves it to the account. */
export async function addPasskey() {
    const { publicKey } = await fetchOptions<PublicKeyCredentialCreationOptionsJSON>('/account/passkeys/options');
    const credential = await navigator.credentials.create({
        publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(publicKey),
    });

    await send('/account/passkeys', credential, { name: deviceName() });
}

export async function logInWithPasskey() {
    const { publicKey } = await fetchOptions<PublicKeyCredentialRequestOptionsJSON>('/passkey-login/options');
    const credential = await navigator.credentials.get({
        publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(publicKey),
    });

    await send('/passkey-login', credential, {});
}

export function failureOf(error: unknown): PasskeyFailure {
    const name = error instanceof DOMException ? error.name : '';
    if (name === 'NotAllowedError' || name === 'AbortError') return 'cancelled';

    return name === 'InvalidStateError' ? 'duplicate' : 'failed';
}

async function fetchOptions<T>(url: string): Promise<{ publicKey: T }> {
    const token = /(?:^|; )XSRF-TOKEN=([^;]*)/.exec(document.cookie)?.[1] ?? '';
    const response = await fetch(url, {
        method: 'POST',
        headers: { Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(token) },
    });
    if (!response.ok) throw new Error(`${url} returned ${response.status}`);

    return response.json() as Promise<{ publicKey: T }>;
}

function send(url: string, credential: Credential | null, data: Record<string, string>) {
    const json = JSON.stringify((credential as PublicKeyCredential).toJSON());

    return new Promise<void>((resolve) => {
        router.post(url, { ...data, credential: json }, { preserveScroll: true, onFinish: () => resolve() });
    });
}

function deviceName() {
    const agent = navigator.userAgent;
    const devices = { iPhone: 'iPhone', iPad: 'iPad', Android: 'Android', Windows: 'Windows', Macintosh: 'Mac' };
    const match = Object.entries(devices).find(([word]) => agent.includes(word));

    return match?.[1] ?? 'Linux';
}
