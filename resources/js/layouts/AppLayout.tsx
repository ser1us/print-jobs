import { Form, Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, type ReactNode } from 'react';
import { useLocale, useT } from '../lang';
import { currentEndpoint } from '../push';

interface SharedProps {
    [key: string]: unknown;
    name: string;
    auth: { user: { name: string; access: string } | null; admin: boolean; pending: number; unread: number };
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

    // The side panel stays in the same place on every page of an admin.
    const width = wide || props.auth.admin ? 'max-w-[112rem]' : 'max-w-5xl';

    return (
        <div className="flex min-h-screen flex-col bg-stone-50 text-stone-900">
            <Head title={title} />
            <header className="border-b border-stone-200 bg-white">
                <div
                    className={`mx-auto flex ${width} flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3`}
                >
                    <Link href="/" className="font-semibold">
                        {props.name}
                    </Link>
                    {(props.auth.admin || props.auth.user?.access === 'approved') && <SearchBox />}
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
            <div className={`mx-auto w-full flex-1 ${width} ${props.auth.admin ? 'lg:flex' : ''}`}>
                {props.auth.admin && <AdminNav pending={props.auth.pending} />}
                <main className={`flex min-w-0 flex-1 flex-col gap-6 px-4 py-8 ${wide ? '' : 'max-w-5xl'}`}>
                    {typeof status === 'string' && (
                        <p role="status" className="rounded-md bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                            {status}
                        </p>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}

function SearchBox() {
    const t = useT();
    const url = usePage().url;
    const query = url.startsWith('/search') ? (new URLSearchParams(url.split('?')[1]).get('q') ?? '') : '';

    return (
        <Form
            action="/search"
            method="get"
            role="search"
            className="order-last w-full sm:order-none sm:w-auto sm:flex-1"
        >
            <input
                key={query}
                type="search"
                name="q"
                required
                maxLength={200}
                defaultValue={query}
                aria-label={t('Search prints')}
                placeholder={t('Search prints')}
                className="w-full rounded-md border border-stone-300 bg-white px-3 py-1.5 text-sm sm:max-w-xs"
            />
        </Form>
    );
}

function AdminNav({ pending }: { pending: number }) {
    const t = useT();
    const path = usePage().url.split('?')[0];
    const links = [
        { href: '/', label: t('Board'), current: path === '/' || path.startsWith('/prints/') },
        { href: '/statistics', label: t('Statistics'), current: path === '/statistics' },
        { href: '/printers', label: t('Printers'), current: path === '/printers' },
        { href: '/delivery-fees', label: t('Delivery fees'), current: path === '/delivery-fees' },
        { href: '/people', label: t('People'), current: path === '/people', badge: pending },
    ];

    return (
        <nav
            aria-label={t('Administration')}
            className="border-b border-stone-200 bg-white text-sm lg:w-44 lg:shrink-0 lg:border-r lg:border-b-0 lg:bg-transparent"
        >
            <div className="flex gap-1 overflow-x-auto p-2 lg:sticky lg:top-0 lg:flex-col lg:py-8">
                {links.map(({ href, label, current, badge = 0 }) => (
                    <Link
                        key={href}
                        href={href}
                        aria-current={current ? 'page' : undefined}
                        className="flex shrink-0 items-center justify-between gap-2 rounded-md px-3 py-2 text-stone-700 hover:bg-stone-100 aria-[current=page]:bg-teal-50 aria-[current=page]:font-medium aria-[current=page]:text-teal-950"
                    >
                        {label}
                        {badge > 0 && (
                            <span className="rounded-full bg-amber-200 px-2 py-0.5 text-xs font-medium whitespace-nowrap text-amber-950">
                                {t(':count new', { count: badge })}
                            </span>
                        )}
                    </Link>
                ))}
            </div>
        </nav>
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
