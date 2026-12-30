import { Form, usePage } from '@inertiajs/react';
import { NewPassword } from '../components/NewPassword';
import { primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';

export default function Password({ email }: { email: string }) {
    const t = useT();
    const { url } = usePage();

    return (
        <AppLayout title={t('Set your password')}>
            <div className="mx-auto flex w-full max-w-sm flex-col gap-6 pt-12">
                <div className="flex flex-col gap-2">
                    <h1 className="text-2xl font-semibold">{t('Set your password')}</h1>
                    <p className="text-sm break-words text-stone-600">{t('For :email', { email })}</p>
                </div>
                <Form
                    action={url}
                    method="post"
                    resetOnError={['password', 'password_confirmation']}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="username" autoComplete="username" value={email} readOnly />
                            <NewPassword error={errors.password} />
                            <button disabled={processing} className={primaryButton}>
                                {t('Save and log in')}
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
