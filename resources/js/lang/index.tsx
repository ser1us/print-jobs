import { usePage } from '@inertiajs/react';
import { Fragment, type ReactNode } from 'react';
import { de } from './de';

export type Locale = 'en' | 'de';

/** The English texts are the keys, so a text without a German translation is a type error. */
export type Text = keyof typeof de;

export type Translate = (text: Text, values?: Record<string, string | number>) => string;

export function useLocale(): Locale {
    return usePage<{ locale?: Locale }>().props.locale === 'de' ? 'de' : 'en';
}

export function useT(): Translate {
    const locale = useLocale();

    return (text, values = {}) =>
        (locale === 'de' ? de[text] : text).replace(/:(\w+)/g, (match, name: string) => String(values[name] ?? match));
}

/** A translated text with elements, such as links, in place of its placeholders. */
export function Rich({ text, values }: { text: Text; values: Record<string, ReactNode> }) {
    const t = useT();

    return t(text)
        .split(/:(\w+)/)
        .map((part, index) => <Fragment key={index}>{index % 2 === 1 ? values[part] : part}</Fragment>);
}
