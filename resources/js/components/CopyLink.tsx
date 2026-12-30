import { useState } from 'react';
import { useT } from '../lang';
import { input } from './ui';

export function CopyLink({ link }: { link: string }) {
    const t = useT();
    const [copied, setCopied] = useState(false);

    return (
        <span className="flex w-full items-center gap-2">
            <input
                readOnly
                value={link}
                aria-label={t('Link')}
                onFocus={(event) => event.target.select()}
                className={`${input} min-w-0 text-stone-600`}
            />
            <button
                type="button"
                onClick={() => void navigator.clipboard.writeText(link).then(() => setCopied(true))}
                className="cursor-pointer rounded-md border border-stone-300 bg-white px-3 py-2 text-sm font-medium whitespace-nowrap hover:bg-stone-100"
            >
                {t(copied ? 'Copied' : 'Copy link')}
            </button>
        </span>
    );
}
