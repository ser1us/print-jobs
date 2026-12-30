import { Form, Link, router, usePoll } from '@inertiajs/react';
import { useState } from 'react';
import { CopyLink } from '../components/CopyLink';
import { Field, input, primaryButton } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';

type Access = 'pending' | 'approved' | 'blocked';

interface Person {
    id: number;
    name: string;
    email: string;
    access: Access;
    admin: boolean;
    owner: boolean;
}

const smallButton =
    'cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100';

interface Props {
    people: Person[];
    invites: { id: number; email: string; link: string }[];
    canChooseAdmins: boolean;
}

export default function People({ people, invites, canChooseAdmins }: Props) {
    const t = useT();
    usePoll(30_000, { only: ['people', 'invites', 'auth'] });
    const group = (access: Access) =>
        people.filter((person) => (person.admin ? access === 'approved' : person.access === access));

    return (
        <AppLayout title={t('People')}>
            <h1 className="text-2xl font-semibold">{t('People')}</h1>
            <Group title={t('Waiting for approval')} people={group('pending')} empty={t('Nobody is waiting.')} />
            <Group
                title={t('Approved')}
                people={group('approved')}
                empty={t('Nobody yet.')}
                canChooseAdmins={canChooseAdmins}
            />
            {group('blocked').length > 0 && <Group title={t('Blocked')} people={group('blocked')} empty="" />}
            <section className="flex max-w-xl flex-col gap-3">
                <h2 className="font-semibold">{t('Invite someone')}</h2>
                <p className="text-sm text-stone-600">
                    {t(
                        'You get a link to send them yourself, for example by chat. It works once, for 30 days, and they can start right away.',
                    )}
                </p>
                <Form action="/invites" method="post" resetOnSuccess className="flex items-end gap-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex-1">
                                <Field label={t('Email')} error={errors.email}>
                                    <input name="email" type="email" required className={input} />
                                </Field>
                            </div>
                            <button disabled={processing} className={primaryButton}>
                                {t('Create link')}
                            </button>
                        </>
                    )}
                </Form>
                <ul className="flex flex-col gap-2 text-sm">
                    {invites.map((invite) => (
                        <li key={invite.id} className="flex flex-wrap items-center justify-between gap-2">
                            <span className="min-w-0 break-words">{invite.email}</span>
                            <Link
                                href={`/invites/${invite.id}`}
                                method="delete"
                                as="button"
                                preserveScroll
                                className={smallButton}
                            >
                                {t('Remove')}
                            </Link>
                            <CopyLink link={invite.link} />
                        </li>
                    ))}
                </ul>
            </section>
        </AppLayout>
    );
}

function Group({
    title,
    people,
    empty,
    canChooseAdmins = false,
}: {
    title: string;
    people: Person[];
    empty: string;
    canChooseAdmins?: boolean;
}) {
    const t = useT();

    const [link, setLink] = useState<{ id: number; url: string } | null>(null);

    function newPassword(person: Person) {
        router.post(
            `/people/${person.id}/password-link`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: ({ flash }) => {
                    const url = (flash as Record<string, unknown> | undefined)?.link;
                    if (typeof url === 'string') setLink({ id: person.id, url });
                },
            },
        );
    }

    function makeAdmin(person: Person) {
        const question = t(
            "Make :name an admin? They'll see everyone's prints and email addresses, and can approve prints and people.",
            { name: person.name },
        );
        if (window.confirm(question)) router.put(`/people/${person.id}/admin`, {}, { preserveScroll: true });
    }

    const setAccess = (person: Person, access: Access) =>
        router.put(`/people/${person.id}`, { access }, { preserveScroll: true });

    return (
        <section aria-label={title} className="flex flex-col gap-3">
            <h2 className="font-semibold">{title}</h2>
            {people.length === 0 ? (
                <p className="text-sm text-stone-600">{empty}</p>
            ) : (
                <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white text-sm">
                    {people.map((person) => (
                        <li key={person.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                            <span className="min-w-0">
                                <span className="block font-medium break-words">{person.name}</span>
                                <span className="break-words text-stone-600">{person.email}</span>
                            </span>
                            {person.admin ? (
                                <span className="flex items-center gap-3 text-stone-600">
                                    {t(person.owner ? 'Owner' : 'Admin')}
                                    {canChooseAdmins && (
                                        <button
                                            type="button"
                                            onClick={() => newPassword(person)}
                                            className={smallButton}
                                        >
                                            {t('New password')}
                                        </button>
                                    )}
                                    {canChooseAdmins && !person.owner && (
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.delete(`/people/${person.id}/admin`, { preserveScroll: true })
                                            }
                                            className={`${smallButton} text-red-700`}
                                        >
                                            {t('Remove admin')}
                                        </button>
                                    )}
                                </span>
                            ) : (
                                <span className="flex flex-wrap gap-2">
                                    {person.access === 'approved' && (
                                        <button
                                            type="button"
                                            onClick={() => newPassword(person)}
                                            className={smallButton}
                                        >
                                            {t('New password')}
                                        </button>
                                    )}
                                    {person.access !== 'approved' && (
                                        <button
                                            type="button"
                                            onClick={() => setAccess(person, 'approved')}
                                            className={smallButton}
                                        >
                                            {t(person.access === 'blocked' ? 'Unblock' : 'Approve')}
                                        </button>
                                    )}
                                    {canChooseAdmins && person.access === 'approved' && (
                                        <button type="button" onClick={() => makeAdmin(person)} className={smallButton}>
                                            {t('Make admin')}
                                        </button>
                                    )}
                                    {person.access !== 'blocked' && (
                                        <button
                                            type="button"
                                            onClick={() => setAccess(person, 'blocked')}
                                            className={`${smallButton} text-red-700`}
                                        >
                                            {t('Block')}
                                        </button>
                                    )}
                                </span>
                            )}
                            {link?.id === person.id && (
                                <div className="flex w-full flex-col gap-2">
                                    <p className="text-stone-600">
                                        {t(
                                            'Send this link to :name. It works once, for 7 days, and lets them set a new password.',
                                            { name: person.name },
                                        )}
                                    </p>
                                    <CopyLink link={link.url} />
                                </div>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
