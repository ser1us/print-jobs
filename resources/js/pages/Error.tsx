import { useT, type Text } from '../lang';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const messages: Record<number, Text> = {
    403: "You can't do that, or this link has expired or was already used.",
    404: "This page doesn't exist.",
    413: 'This file is too big.',
    419: 'This page has expired. Reload it and try again.',
    429: 'That was a bit much at once. Try again later.',
    503: 'The site is being worked on. Try again in a moment.',
};

export default function Error({ error }: Props) {
    const t = useT();
    const message = messages[error.status] ?? 'Something went wrong. Try again in a moment.';

    return (
        <>
            <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
                <main className="flex items-center gap-4 text-[#706f6c]">
                    <span className="border-r border-[#1b1b18]/10 pr-4 text-lg font-medium text-[#1b1b18]">
                        {error.status}
                    </span>
                    <p className="text-sm">{t(message)}</p>
                </main>
            </div>
        </>
    );
}
