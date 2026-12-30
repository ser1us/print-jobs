import { useT } from '../lang';
import { Field, input } from './ui';

export function NewPassword({ error }: { error?: string }) {
    const t = useT();

    return (
        <>
            <Field label={t('New password (at least 8 characters)')} error={error}>
                <input
                    name="password"
                    type="password"
                    autoComplete="new-password"
                    minLength={8}
                    required
                    className={input}
                />
            </Field>
            <Field label={t('Repeat the password')}>
                <input
                    name="password_confirmation"
                    type="password"
                    autoComplete="new-password"
                    required
                    className={input}
                />
            </Field>
        </>
    );
}
