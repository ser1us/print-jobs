import { Link } from '@inertiajs/react';
import { useT } from '../lang';
import type { UnreadComment } from '../types/print';

export function UnreadComments({ unread }: { unread: UnreadComment[] }) {
    const t = useT();
    if (unread.length === 0) return null;

    return (
        <section
            aria-label={t('Unread comments')}
            className="flex flex-col gap-3 rounded-lg border border-teal-200 bg-teal-50 p-4 text-sm"
        >
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <h2 className="font-semibold">{t('Unread comments')}</h2>
                <Link
                    href="/unread-comments"
                    method="delete"
                    as="button"
                    preserveScroll
                    preserveState
                    className="cursor-pointer text-teal-800 underline"
                >
                    {t('Mark all as read')}
                </Link>
            </div>
            <ul className="flex max-h-60 flex-col gap-2 overflow-y-auto">
                {unread.map((comment) => (
                    <li key={comment.id}>
                        <Link href={`/prints/${comment.print_id}`} className="block hover:underline">
                            <span className="font-medium">{comment.title}</span>{' '}
                            <span className="text-stone-600">
                                #{comment.print_id} · {comment.author}
                            </span>
                            <span className="line-clamp-2 break-words">{comment.body}</span>
                        </Link>
                    </li>
                ))}
            </ul>
        </section>
    );
}
