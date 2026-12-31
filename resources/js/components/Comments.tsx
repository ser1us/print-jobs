import { Link, router, useForm, usePage, usePoll } from '@inertiajs/react';
import { useEffect, useRef, type SubmitEvent } from 'react';
import { useLocale, useT } from '../lang';
import type { PushSettings } from '../push';
import type { Comment } from '../types/print';
import { PushToggle } from './PushToggle';
import { Field, input, primaryButton } from './ui';

export function Comments({ printId, comments, push }: { printId: number; comments: Comment[]; push: PushSettings }) {
    const t = useT();
    const locale = useLocale();
    const { unread } = usePage<{ auth: { unread: number } }>().props.auth;
    usePoll(10_000, { only: ['print', 'comments', 'twintPhone', 'bankAccount', 'ahead', 'auth'] });

    const latest = comments.at(-1)?.id ?? 0;
    const read = useRef(0);
    useEffect(() => {
        // A page in a background tab keeps refreshing, but nobody has read it.
        const markRead = () => {
            if (document.hidden || unread === 0 || latest <= read.current) return;
            read.current = latest;
            router.post(
                `/prints/${printId}/reads`,
                { comment_id: latest },
                { only: ['auth'], async: true, showProgress: false, preserveScroll: true, preserveState: true },
            );
        };
        markRead();
        document.addEventListener('visibilitychange', markRead);

        return () => document.removeEventListener('visibilitychange', markRead);
    }, [printId, latest, unread]);

    const { data, setData, post, processing, errors, reset } = useForm({ body: '' });
    const when = (time: string) =>
        new Date(time).toLocaleString(locale === 'de' ? 'de-CH' : 'en-GB', { dateStyle: 'medium', timeStyle: 'short' });

    function submit(event: SubmitEvent) {
        event.preventDefault();
        post(`/prints/${printId}/comments`, { preserveScroll: true, preserveState: true, onSuccess: () => reset() });
    }

    return (
        <section aria-label={t('Comments')} className="flex max-w-2xl flex-col gap-4 border-t border-stone-200 pt-6">
            <h2 className="font-semibold">{t('Comments')}</h2>
            {comments.length > 0 && (
                <ul className="flex flex-col gap-3 text-sm">
                    {comments.map((comment) => (
                        <li
                            key={comment.id}
                            className={`rounded-md border p-3 ${comment.staff ? 'border-teal-200 bg-teal-50' : 'border-stone-200 bg-white'}`}
                        >
                            <p className="flex flex-wrap items-baseline justify-between gap-x-4 text-stone-600">
                                <span>
                                    <span className="font-medium text-stone-900">{comment.author}</span>
                                    {comment.staff && ` (${t('admin')})`} ·{' '}
                                    <time dateTime={comment.created_at}>{when(comment.created_at)}</time>
                                </span>
                                {comment.mine && (
                                    <Link
                                        href={`/comments/${comment.id}`}
                                        method="delete"
                                        as="button"
                                        preserveScroll
                                        preserveState
                                        onBefore={() => confirm(t('Delete this comment?'))}
                                        className="cursor-pointer text-xs text-red-700 hover:underline"
                                    >
                                        {t('Delete')}
                                    </Link>
                                )}
                            </p>
                            <p className="mt-1 break-words whitespace-pre-wrap">{comment.body}</p>
                        </li>
                    ))}
                </ul>
            )}
            <form onSubmit={submit} className="flex flex-col gap-3">
                <Field label={t('Write a comment')} error={errors.body}>
                    <textarea
                        rows={3}
                        maxLength={2000}
                        required
                        value={data.body}
                        onChange={(event) => setData('body', event.target.value)}
                        className={input}
                    />
                </Field>
                <button disabled={processing} className={`${primaryButton} self-start`}>
                    {t('Send comment')}
                </button>
            </form>
            <PushToggle settings={push} offer />
        </section>
    );
}
