import { Link, usePoll } from '@inertiajs/react';
import { PrintList } from '../../components/PrintList';
import { PushBanner } from '../../components/PushBanner';
import { primaryButton } from '../../components/ui';
import { UnreadComments } from '../../components/UnreadComments';
import { useT } from '../../lang';
import AppLayout from '../../layouts/AppLayout';
import type { PushSettings } from '../../push';
import type { Print, UnreadComment } from '../../types/print';

interface Props {
    prints: Print[];
    unread: UnreadComment[];
    /** How many prints come first, by print id. It's only there for prints that still wait. */
    ahead: Record<number, number>;
    push: PushSettings;
}

export default function Index({ prints, unread, ahead, push }: Props) {
    const t = useT();
    usePoll(30_000, { only: ['prints', 'unread', 'ahead', 'auth'] });

    return (
        <AppLayout title={t('Prints')}>
            <div className="flex items-center justify-between gap-4">
                <h1 className="text-2xl font-semibold">{t('Your prints')}</h1>
                <Link href="/prints/create" className={primaryButton}>
                    {t('New print')}
                </Link>
            </div>
            <PushBanner settings={push} />
            <UnreadComments unread={unread} />
            {prints.length === 0 ? (
                <p className="text-stone-600">{t('Nothing here yet. Start by uploading a 3MF or STL file.')}</p>
            ) : (
                <PrintList prints={prints} ahead={ahead} />
            )}
        </AppLayout>
    );
}
