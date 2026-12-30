import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, type ReactNode } from 'react';
import { useLocale, useT } from '../lang';
import { currentEndpoint } from '../push';

interface SharedProps {
    [key: string]: unknown;
    name: string;
    auth: { user: { name: string } | null; admin: boolean; pending: number; unread: number };
}

export default function AppLayout({
    title,
    wide = false,
    children,
}: {
    title: string;
    wide?: boolean;
    children: ReactNode;
}) {
    const { props, flash } = usePage<SharedProps>();
    const status = (flash as Record<string, unknown> | undefined)?.status;

    const t = useT();
    const locale = useLocale();
    useEffect(() => {
        document.documentElement.lang = locale;
    }, [locale]);

    const width = wide ? 'max-w-[100rem]' : 'max-w-5xl';

    return (
        <div className="min-h-screen bg-stone-50 text-stone-900">
            <Head title={title} />
            <header className="border-b border-stone-200 bg-white">
                <div
                    className={`mx-auto flex ${width} flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3`}
                >
                    <Link href="/" className="font-semibold">
                        {props.name}
                    </Link>
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-stone-600">
                        {props.auth.user && (
                            <>
                                {props.auth.unread > 0 && (
                                    <Link
                                        href="/"
                                        className="rounded-full bg-teal-100 px-2 py-0.5 text-xs font-medium text-teal-950 hover:underline"
                                    >
                                        {t('Unread: :count', { count: props.auth.unread })}
                                    </Link>
                                )}
                                {props.auth.admin && (
                                    <Link href="/printers" className="hover:underline">
                                        {t('Printers')}
                                    </Link>
                                )}
                                {props.auth.admin && (
                                    <Link href="/people" className="hover:underline">
                                        {t('People')}
                                        {props.auth.pending > 0 && (
                                            <span className="ml-1.5 rounded-full bg-amber-200 px-2 py-0.5 text-xs font-medium text-amber-950">
                                                {t(':count new', { count: props.auth.pending })}
                                            </span>
                                        )}
                                    </Link>
                                )}
                                <Link href="/account" className="hover:underline">
                                    <span className="hidden sm:inline">{props.auth.user.name}</span>
                                    <span className="sm:hidden">{t('Account')}</span>
                                    <span className="hidden sm:inline">{props.auth.admin && ` (${t('admin')})`}</span>
                                </Link>
                                <button type="button" onClick={logOut} className="cursor-pointer hover:underline">
                                    {t('Log out')}
                                </button>
                            </>
                        )}
                        <LanguageSwitcher />
                    </div>
                </div>
            </header>
            <main className={`mx-auto flex ${width} flex-col gap-6 px-4 py-8`}>
                {typeof status === 'string' && (
                    <p role="status" className="rounded-md bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {status}
                    </p>
                )}
                {children}
            </main>
        </div>
    );
}

async function logOut() {
    router.post('/logout', { push_endpoint: await currentEndpoint().catch(() => null) });
}

const languages = [
    { locale: 'de', name: 'Deutsch' },
    { locale: 'en', name: 'English' },
] as const;

function LanguageSwitcher() {
    const current = useLocale();

    return (
        <div className="flex overflow-hidden rounded-md border border-stone-300 text-xs font-medium">
            {languages.map(({ locale, name }) => (
                <Link
                    key={locale}
                    href="/locale"
                    method="put"
                    data={{ locale }}
                    as="button"
                    preserveScroll
                    preserveState
                    lang={locale}
                    aria-label={name}
                    title={name}
                    aria-pressed={current === locale}
                    className="cursor-pointer px-2 py-1 uppercase hover:bg-stone-100 aria-pressed:bg-stone-700 aria-pressed:text-white"
                >
                    {locale}
                </Link>
            ))}
        </div>
    );
}
