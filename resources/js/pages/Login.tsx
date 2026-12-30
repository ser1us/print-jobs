import { Form, Link } from '@inertiajs/react';
import { PasskeyButton } from '../components/PasskeyButton';
import { Field, input, primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';
import { logInWithPasskey } from '../passkeys';

export default function Login({ devLogin, inviteOnly }: { devLogin: boolean; inviteOnly: boolean }) {
    const t = useT();

    return (
        <AppLayout title={t('Log in')}>
            <div className="mx-auto flex w-full max-w-sm flex-col gap-6 pt-12">
                <div className="flex flex-col gap-2">
                    <h1 className="text-2xl font-semibold">{t('Get something 3D printed')}</h1>
                    <p className="text-sm text-stone-600">
                        {t('Upload a model, pick a filament and see roughly what it will cost.')}
                    </p>
                </div>
                <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <Field label={t('Email')} error={errors.email}>
                                <input
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    required
                                    autoFocus
                                    className={input}
                                />
                            </Field>
                            <Field label={t('Password')} error={errors.password}>
                                <input
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    className={input}
                                />
                            </Field>
                            <button disabled={processing} className={primaryButton}>
                                {t('Log in')}
                            </button>
                        </>
                    )}
                </Form>
                <PasskeyButton label="Log in with a passkey" action={logInWithPasskey} />
                <p className="text-sm text-stone-600">
                    {t('New here?')}{' '}
                    {inviteOnly ? (
                        t('You need an invitation. Ask the person who prints for you to send you a link.')
                    ) : (
                        <Link href="/register" className="text-teal-800 underline">
                            {t('Create an account')}
                        </Link>
                    )}
                    <br />
                    {t('Forgot your password? Ask the person who prints for you to send you a new link.')}
                </p>
                {devLogin && (
                    <Form
                        action="/dev-login"
                        method="post"
                        className="flex flex-col gap-3 border-t border-stone-200 pt-6"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label={t('Development login (this computer only)')} error={errors.email}>
                                    <input name="email" type="email" required className={input} />
                                </Field>
                                <button disabled={processing} className={primaryButton}>
                                    {t('Log in without a password')}
                                </button>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </AppLayout>
    );
}
