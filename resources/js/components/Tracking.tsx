import { useState } from 'react';
import { useT } from '../lang';

export function trackingUrl(code: string): string {
    return `https://www.post.ch/swisspost-tracking?formattedParcelCodes=${encodeURIComponent(code)}`;
}

export function Tracking({ code }: { code: string }) {
    const t = useT();
    const [copied, setCopied] = useState(false);

    return (
        <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span className="break-all tabular-nums">{code}</span>
            <button
                type="button"
                onClick={() => void navigator.clipboard.writeText(code).then(() => setCopied(true))}
                className="cursor-pointer rounded-md border border-stone-300 bg-white px-2.5 py-1 text-xs font-medium hover:bg-stone-100"
            >
                {t(copied ? 'Copied' : 'Copy')}
            </button>
            <a href={trackingUrl(code)} target="_blank" rel="noreferrer" className="text-teal-800 underline">
                {t('Track with Swiss Post')}
            </a>
        </span>
    );
}
