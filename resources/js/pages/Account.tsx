import { Form, usePage } from '@inertiajs/react';
import { NewPassword } from '../components/NewPassword';
import { Field, input, primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';

export default function Account() {
    const t = useT();
    const { user } = usePage<{ auth: { user: { name: string; email: string } } }>().props.auth;

    return (
        <AppLayout title={t('Your account')}>
            <div className="flex max-w-sm flex-col gap-10">
                <div>
                    <h1 className="text-2xl font-semibold">{t('Your account')}</h1>
                    <p className="text-sm break-words text-stone-600">{user.email}</p>
                </div>
                <Form action="/account" method="put" className="flex flex-col gap-4">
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
                <Form
                    action="/account/password"
                    method="put"
                    resetOnSuccess
                    resetOnError
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <h2 className="font-semibold">{t('Change your password')}</h2>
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
            </div>
        </AppLayout>
    );
}
