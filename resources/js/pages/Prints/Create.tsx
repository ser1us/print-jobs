import { Form } from '@inertiajs/react';
import { Field, input, primaryButton } from '../../components/ui';
import { useT } from '../../lang';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    const t = useT();

    return (
        <AppLayout title={t('New print')}>
            <h1 className="text-2xl font-semibold">{t('New print')}</h1>
            <Form action="/prints" method="post" className="flex max-w-xl flex-col gap-5">
                {({ errors, processing, progress }) => (
                    <>
                        <Field label={t('3MF or STL file (up to 100 MB)')} error={errors.file}>
                            <input name="file" type="file" accept=".3mf,.stl" className={input} />
                        </Field>
                        <Field label={t('MakerWorld or Printables link')} error={errors.source_url}>
                            <input name="source_url" type="url" placeholder="https://" className={input} />
                        </Field>
                        <p className="text-sm text-stone-600">
                            {t(
                                'A link on its own works too. The 3D preview and price estimate need the file, which you can also add in the next step.',
                            )}
                        </p>
                        <Field label={t('Name (optional)')} error={errors.title}>
                            <input name="title" maxLength={255} className={input} />
                        </Field>
                        <button disabled={processing} className={`${primaryButton} self-start`}>
                            {!processing
                                ? t('Continue')
                                : progress?.percentage && progress.percentage < 100
                                  ? t('Uploading :percent%', { percent: Math.round(progress.percentage) })
                                  : t('Reading the model…')}
                        </button>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
