import { Form } from '@inertiajs/react';
import { Field, input, primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';

export default function Login({ devLogin }: { devLogin: boolean }) {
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
                <a href="/auth/google/redirect" className={primaryButton}>
                    {t('Continue with Google')}
                </a>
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
                                    {t('Log in without Google')}
                                </button>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </AppLayout>
    );
}
