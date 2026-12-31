import { router } from '@inertiajs/react';
import { BarList, ChartCard, MonthChart } from '../components/Charts';
import { Swatch } from '../components/ui';
import { useT } from '../lang';
import AppLayout from '../layouts/AppLayout';
import { francs } from '../types/print';

interface Props {
    year: number;
    years: number[];
    summary: {
        totals: {
            income: number;
            delivery: number;
            material: number;
            orders: number;
            finished: number;
            copies: number;
            grams: number;
        };
        /** Rappen and orders for each month. */
        income: number[];
        orders: number[];
        filaments: { name: string; vendor: string; colors: string[]; grams: number }[];
        customers: { name: string; rappen: number }[];
        printers: { name: string; prints: number }[];
    };
}

function weight(grams: number): string {
    return grams >= 1000 ? `${(grams / 1000).toFixed(1)} kg` : `${Math.round(grams)} g`;
}

export default function Statistics({ year, years, summary }: Props) {
    const t = useT();
    const { totals } = summary;

    return (
        <AppLayout title={t('Statistics')} wide>
            <div className="flex flex-wrap items-center gap-4">
                <h1 className="text-2xl font-semibold">{t('Statistics')}</h1>
                <select
                    aria-label={t('Year')}
                    value={year}
                    onChange={(event) =>
                        router.get(
                            '/statistics',
                            { year: event.target.value },
                            { preserveState: true, preserveScroll: true, replace: true },
                        )
                    }
                    className="rounded-md border border-stone-300 bg-white px-3 py-1.5 text-sm"
                >
                    {years.map((option) => (
                        <option key={option}>{option}</option>
                    ))}
                </select>
            </div>
            <dl className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                <Tile label={t('Income')} value={francs(totals.income)} note={t('Prints paid in :year', { year })} />
                <Tile
                    label={t('Left for your work')}
                    value={francs(totals.income - totals.material - totals.delivery)}
                    note={t('Without about :material for material and :delivery for delivery', {
                        material: francs(totals.material),
                        delivery: francs(totals.delivery),
                    })}
                />
                <Tile
                    label={t('Orders')}
                    value={String(totals.orders)}
                    note={t('Finished: :count, with :copies copies', { count: totals.finished, copies: totals.copies })}
                />
                <Tile
                    label={t('Filament used')}
                    value={weight(totals.grams)}
                    note={t('Estimated, for finished prints with a file')}
                />
            </dl>
            <div className="grid gap-6 xl:grid-cols-2">
                <ChartCard title={t('Income per month')} note={t('By the day a print was paid')}>
                    <MonthChart
                        name={t('Income')}
                        values={summary.income}
                        format={francs}
                        axis={(rappen) => String(rappen / 100)}
                    />
                </ChartCard>
                <ChartCard title={t('Orders per month')} note={t('By the day a print was sent in')}>
                    <MonthChart name={t('Orders')} values={summary.orders} format={String} axis={String} whole />
                </ChartCard>
            </div>
            <div className="grid gap-6 lg:grid-cols-2 xl:grid-cols-3">
                <ChartCard title={t('Most used filaments')} note={t('Finished prints ordered in :year', { year })}>
                    <BarList
                        bars={summary.filaments.map((filament) => ({
                            label: [filament.vendor, filament.name].filter(Boolean).join(' '),
                            value: filament.grams,
                            mark: <Swatch colors={filament.colors} />,
                        }))}
                        format={weight}
                    />
                </ChartCard>
                <ChartCard title={t('Best customers')} note={t('Prints paid in :year', { year })}>
                    <BarList
                        bars={summary.customers.map(({ name, rappen }) => ({ label: name, value: rappen }))}
                        format={francs}
                    />
                </ChartCard>
                <ChartCard title={t('Prints per printer')} note={t('Finished prints ordered in :year', { year })}>
                    <BarList
                        bars={summary.printers.map(({ name, prints }) => ({
                            label: name || t('No printer chosen'),
                            value: prints,
                        }))}
                        format={String}
                    />
                </ChartCard>
            </div>
        </AppLayout>
    );
}

function Tile({ label, value, note }: { label: string; value: string; note: string }) {
    return (
        <div className="flex flex-col gap-1 rounded-lg border border-stone-200 bg-white p-5">
            <dt className="text-sm text-stone-600">{label}</dt>
            <dd className="text-2xl font-semibold">{value}</dd>
            <dd className="text-sm text-stone-600">{note}</dd>
        </div>
    );
}
