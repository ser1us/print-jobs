import { useState, type ReactNode } from 'react';
import { useLocale, useT } from '../lang';

const height = 180;

/** Round steps from zero to at least the largest value. */
function ticks(largest: number, whole: boolean): number[] {
    const rough = Math.max(largest, whole ? 4 : 1) / 4;
    const power = 10 ** Math.floor(Math.log10(rough));
    let step = [1, 2, 5, 10].map((factor) => factor * power).find((candidate) => candidate >= rough) ?? rough;
    if (whole) step = Math.max(1, Math.ceil(step));

    return Array.from({ length: Math.ceil(largest / step) + 1 || 1 }, (_, index) => index * step);
}

export function ChartCard({ title, note, children }: { title: string; note?: string; children: ReactNode }) {
    return (
        <section className="flex min-w-0 flex-col gap-4 rounded-lg border border-stone-200 bg-white p-5">
            <div>
                <h2 className="font-semibold">{title}</h2>
                {note && <p className="text-sm text-stone-600">{note}</p>}
            </div>
            {children}
        </section>
    );
}

interface MonthChartProps {
    /** What the values are, for the table. */
    name: string;
    values: number[];
    format: (value: number) => string;
    axis: (value: number) => string;
    /** Whether the axis may only have whole numbers. */
    whole?: boolean;
}

export function MonthChart({ name, values, format, axis, whole = false }: MonthChartProps) {
    const t = useT();
    const locale = useLocale();
    const [active, setActive] = useState<number | null>(null);
    const largest = Math.max(...values);
    const steps = ticks(largest, whole);
    if (steps.length === 1) steps.push(1);
    const top = steps[steps.length - 1];
    const month = (index: number, style: 'narrow' | 'short' | 'long') =>
        new Date(2000, index).toLocaleDateString(locale, { month: style });

    if (largest === 0) return <p className="text-sm text-stone-600">{t('Nothing in this year yet.')}</p>;

    return (
        <>
            <div className="flex gap-2 pt-6 text-xs text-stone-600">
                <div aria-hidden className="relative w-12 shrink-0 tabular-nums" style={{ height }}>
                    {steps.map((step) => (
                        <span
                            key={step}
                            className="absolute right-0 translate-y-1/2 whitespace-nowrap"
                            style={{ bottom: (step / top) * height }}
                        >
                            {axis(step)}
                        </span>
                    ))}
                </div>
                <div className="min-w-0 flex-1">
                    <div className="relative" style={{ height }}>
                        {steps.map((step) => (
                            <div
                                key={step}
                                className={`absolute inset-x-0 border-t ${step === 0 ? 'border-stone-400' : 'border-stone-200'}`}
                                style={{ bottom: (step / top) * height }}
                            />
                        ))}
                        <div className="absolute inset-0 flex">
                            {values.map((value, index) => (
                                <div
                                    key={index}
                                    role="img"
                                    tabIndex={0}
                                    aria-label={`${month(index, 'long')}: ${format(value)}`}
                                    onPointerEnter={() => setActive(index)}
                                    onPointerLeave={() => setActive(null)}
                                    onFocus={() => setActive(index)}
                                    onBlur={() => setActive(null)}
                                    className="relative flex h-full flex-1 items-end justify-center px-px outline-offset-2"
                                >
                                    <div
                                        className={`w-full max-w-6 rounded-t ${active === index ? 'bg-teal-700' : 'bg-teal-600'}`}
                                        style={{ height: value > 0 ? Math.max(2, (value / top) * height) : 0 }}
                                    />
                                    {active === index && (
                                        <div
                                            className={`pointer-events-none absolute z-10 rounded-md border border-stone-200 bg-white px-3 py-2 whitespace-nowrap shadow-md ${
                                                index < 3 ? 'left-0' : index > 8 ? 'right-0' : ''
                                            }`}
                                            style={{ bottom: (value / top) * height + 6 }}
                                        >
                                            <strong className="block text-sm text-stone-900">{format(value)}</strong>
                                            {month(index, 'long')}
                                        </div>
                                    )}
                                </div>
                            ))}
                        </div>
                    </div>
                    <div aria-hidden className="mt-2 flex">
                        {values.map((_, index) => (
                            <span key={index} className="flex-1 text-center">
                                <span className="sm:hidden">{month(index, 'narrow')}</span>
                                <span className="hidden sm:inline">{month(index, 'short')}</span>
                            </span>
                        ))}
                    </div>
                </div>
            </div>
            <details className="text-sm">
                <summary className="cursor-pointer text-teal-800">{t('Show as a table')}</summary>
                <table className="mt-3 w-full max-w-sm">
                    <thead>
                        <tr className="border-b border-stone-300 text-left">
                            <th className="py-1 font-medium">{t('Month')}</th>
                            <th className="py-1 text-right font-medium">{name}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {values.map((value, index) => (
                            <tr key={index} className="border-b border-stone-100">
                                <td className="py-1">{month(index, 'long')}</td>
                                <td className="py-1 text-right tabular-nums">{format(value)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </details>
        </>
    );
}

interface Bar {
    label: string;
    value: number;
    /** Something to show before the label, such as a filament's colour. */
    mark?: ReactNode;
}

/** Bars with their values written out, so there is nothing left to show on hover. */
export function BarList({ bars, format }: { bars: Bar[]; format: (value: number) => string }) {
    const t = useT();
    const largest = Math.max(...bars.map((bar) => bar.value));
    if (bars.length === 0) return <p className="text-sm text-stone-600">{t('Nothing in this year yet.')}</p>;

    return (
        <ol className="flex flex-col gap-3 text-sm">
            {bars.map((bar, index) => (
                <li key={index} className="flex items-center gap-3">
                    {bar.mark}
                    <div className="min-w-0 flex-1">
                        <span className="block break-words">{bar.label}</span>
                        <div className="flex items-center gap-2">
                            <div
                                className="h-2.5 min-w-0.5 rounded-r bg-teal-600"
                                style={{ width: `${(bar.value / largest) * 75}%` }}
                            />
                            <span className="whitespace-nowrap text-stone-600 tabular-nums">{format(bar.value)}</span>
                        </div>
                    </div>
                </li>
            ))}
        </ol>
    );
}
