import { Form, Link, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import { AddressBook } from '../components/Addresses';
import { NewPassword } from '../components/NewPassword';
import { PasskeyButton } from '../components/PasskeyButton';
import { PushToggle } from '../components/PushToggle';
import { Field, input, primaryButton, secondaryButton } from '../components/ui';
import { useLocale, useT } from '../lang';
import AppLayout from '../layouts/AppLayout';
import { addPasskey } from '../passkeys';
import type { PushSettings } from '../push';
import type { Address } from '../types/address';

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

type Passkey = { id: number; name: string; created_at: string; last_used_at: string | null };

export default function Account({
    passkeys,
    addresses,
    push,
}: {
    passkeys: Passkey[];
    addresses: Address[];
    push: PushSettings;
}) {
    const t = useT();
    const { user } = usePage<{ auth: { user: { name: string; email: string } } }>().props.auth;

    return (
        <AppLayout title={t('Your account')}>
            <div className="flex w-full max-w-4xl flex-col gap-6">
                <div>
                    <h1 className="text-2xl font-semibold">{t('Your account')}</h1>
                    <p className="text-sm break-words text-stone-600">{user.email}</p>
                </div>
                <div className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    <Section title={t('Profile')} text={t('This name is shown with your prints and comments.')}>
                        <Form action="/account" method="put" className="flex max-w-sm flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    <Field label={t('Your name')} error={errors.name}>
                                        <input
                                            name="name"
                                            autoComplete="name"
                                            maxLength={100}
                                            required
                                            defaultValue={user.name}
                                            className={input}
                                        />
                                    </Field>
                                    <button disabled={processing} className={`${primaryButton} self-start`}>
                                        {t('Save')}
                                    </button>
                                </>
                            )}
                        </Form>
                    </Section>
                    <Section
                        id="notifications"
                        title={t('Notifications')}
                        text={t('Hear about comments and news on prints, even when this page is closed.')}
                    >
                        <PushToggle settings={push} />
                    </Section>
                    <Section title={t('Addresses')} text={t('Pick one of them when you submit a print.')}>
                        <AddressBook kind="delivery" addresses={addresses} />
                        <AddressBook kind="billing" addresses={addresses} />
                    </Section>
                    <Section
                        title={t('Passkeys')}
                        text={t('Log in with your fingerprint, face or screen lock. Your password keeps working.')}
                    >
                        {passkeys.length > 0 && (
                            <ul className="flex flex-col gap-3 text-sm">
                                {passkeys.map((passkey) => (
                                    <PasskeyRow key={passkey.id} passkey={passkey} />
                                ))}
                            </ul>
                        )}
                        <div className="self-start">
                            <PasskeyButton label="Add a passkey" action={addPasskey} />
                        </div>
                    </Section>
                    <Section title={t('Password')} text={t('Changing it logs out your other devices.')}>
                        <PasswordForm />
                    </Section>
                </div>
            </div>
        </AppLayout>
    );
}

function Section({ id, title, text, children }: { id?: string; title: string; text: string; children: ReactNode }) {
    return (
        <section id={id} aria-label={title} className="grid gap-4 p-5 md:grid-cols-[16rem_1fr] md:gap-10 md:p-6">
            <div className="flex flex-col gap-1">
                <h2 className="font-semibold">{title}</h2>
                <p className="text-sm text-stone-600">{text}</p>
            </div>
            <div className="flex min-w-0 flex-col gap-6">{children}</div>
        </section>
    );
}

function PasskeyRow({ passkey }: { passkey: Passkey }) {
    const t = useT();
    const locale = useLocale();
    const day = (time: string) => new Date(time).toLocaleDateString(locale === 'de' ? 'de-CH' : 'en-GB');
    const [renaming, setRenaming] = useState(false);

    if (renaming) {
        return (
            <li>
                <Form
                    action={`/account/passkeys/${passkey.id}`}
                    method="put"
                    options={{ preserveScroll: true }}
                    onSuccess={() => setRenaming(false)}
                    className="flex max-w-sm flex-col gap-3"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label={t('Name')} error={errors.name}>
                                <input
                                    name="name"
                                    maxLength={50}
                                    required
                                    autoFocus
                                    autoComplete="off"
                                    defaultValue={passkey.name}
                                    className={input}
                                />
                            </Field>
                            <span className="flex gap-2">
                                <button disabled={processing} className={smallButton}>
                                    {t('Save')}
                                </button>
                                <button type="button" onClick={() => setRenaming(false)} className={smallButton}>
                                    {t('Cancel')}
                                </button>
                            </span>
                        </>
                    )}
                </Form>
            </li>
        );
    }

    return (
        <li className="flex items-start justify-between gap-3">
            <span className="min-w-0 break-words">
                <span className="block font-medium">{passkey.name}</span>
                <span className="text-stone-600">
                    {passkey.last_used_at
                        ? t('Last used on :date', { date: day(passkey.last_used_at) })
                        : t('Added on :date', { date: day(passkey.created_at) })}
                </span>
            </span>
            <span className="flex shrink-0 gap-2">
                <button type="button" onClick={() => setRenaming(true)} className={smallButton}>
                    {t('Rename')}
                </button>
                <Link
                    href={`/account/passkeys/${passkey.id}`}
                    method="delete"
                    as="button"
                    preserveScroll
                    onBefore={() => confirm(t('Remove this passkey? You can no longer log in with it.'))}
                    className={smallButton}
                >
                    {t('Remove')}
                </Link>
            </span>
        </li>
    );
}

function PasswordForm() {
    const t = useT();
    const [open, setOpen] = useState(false);

    if (!open) {
        return (
            <button type="button" onClick={() => setOpen(true)} className={`${secondaryButton} self-start`}>
                {t('Change password')}
            </button>
        );
    }

    return (
        <Form
            action="/account/password"
            method="put"
            resetOnSuccess
            resetOnError
            onSuccess={() => setOpen(false)}
            className="flex max-w-sm flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <Field label={t('Current password')} error={errors.current_password}>
                        <input
                            name="current_password"
                            type="password"
                            autoComplete="current-password"
                            required
                            className={input}
                        />
                    </Field>
                    <NewPassword error={errors.password} />
                    <button disabled={processing} className={`${primaryButton} self-start`}>
                        {t('Change password')}
                    </button>
                </>
            )}
        </Form>
    );
}
