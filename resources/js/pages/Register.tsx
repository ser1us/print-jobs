import { Form, Link, usePage } from '@inertiajs/react';
import { NewPassword } from '../components/NewPassword';
import { Field, input, primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';

/** Signs up anyone, or an invited person when there's an email address. */
export default function Register({ email }: { email: string | null }) {
    const t = useT();
    const { url } = usePage();

    return (
        <AppLayout title={t('Create an account')}>
            <div className="mx-auto flex w-full max-w-sm flex-col gap-6 pt-12">
                <div className="flex flex-col gap-2">
                    <h1 className="text-2xl font-semibold">{t('Create an account')}</h1>
                    <p className="text-sm text-stone-600">
                        {t(
                            email
                                ? "You've been invited, so you can start right away."
                                : 'Your account is checked before you can order a print.',
                        )}
                    </p>
                </div>
                <Form
                    action={url}
                    method="post"
                    resetOnError={['password', 'password_confirmation']}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label={t('Your name')} error={errors.name}>
                                <input name="name" autoComplete="name" maxLength={100} required className={input} />
                            </Field>
                            <Field label={t('Email')} error={errors.email}>
                                <input
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    required
                                    readOnly={email !== null}
                                    defaultValue={email ?? ''}
                                    className={`${input} read-only:bg-stone-100`}
                                />
                            </Field>
                            <NewPassword error={errors.password} />
                            <button disabled={processing} className={primaryButton}>
                                {t('Create an account')}
                            </button>
                        </>
                    )}
                </Form>
                {email === null && (
                    <Link href="/login" className="text-sm text-teal-800 underline">
                        {t('I already have an account')}
                    </Link>
                )}
            </div>
        </AppLayout>
    );
}
