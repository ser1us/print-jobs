import type { Text, Translate } from '../lang';
import type { PostalAddress } from './address';

export type PrintStatus = 'draft' | 'submitted' | 'accepted' | 'printing' | 'done' | 'collected' | 'declined';

export interface Estimate {
    grams: number;
    hours: number;
    filament: number;
    electricity: number;
}

export interface Filament {
    id: number;
    name: string;
    vendor: string;
    material: string;
    colors: string[];
}

export interface FilamentOption extends Filament {
    remaining: number;
    /** What every print that isn't finished yet needs together. */
    queued: number;
    estimate: Estimate | null;
}

export type Size = [number, number, number];

export interface Slot {
    color: string;
    triangles: number;
    share: number;
}

export interface Printer {
    id: number;
    name: string;
    /** The build volume in millimetres. */
    width: number;
    depth: number;
    height: number;
    colors: number;
}

export interface Print {
    id: number;
    title: string;
    status: PrintStatus;
    source_url: string | null;
    image_url: string | null;
    geometry: { size: Size; largest: Size; slots: Slot[] | null } | null;
    quantity: number;
    notes: string | null;
    filaments: (Filament & { grams: number })[] | null;
    printer_id: number | null;
    estimate_rappen: number | null;
    /** All that the customer pays, with the delivery. */
    price_rappen: number | null;
    delivery_rappen: number | null;
    decline_reason: string | null;
    /** Null when the customer picks the print up. */
    delivery_address: PostalAddress | null;
    billing_address: PostalAddress | null;
    /** Swiss Post's number of the parcel. */
    tracking_code: string | null;
    paid_at: string | null;
    user?: { name: string; email: string };
    /** Only in lists. */
    comments_count?: number;
}

export interface DeliveryFee {
    id: number;
    zone: 'domestic' | 'abroad';
    max_grams: number;
    rappen: number;
}

export interface Comment {
    id: number;
    body: string;
    created_at: string;
    author: string;
    staff: boolean;
    mine: boolean;
}

export interface UnreadComment {
    id: number;
    print_id: number;
    title: string;
    author: string;
    body: string;
    created_at: string;
}

/** What one customer still has to pay for finished prints. */
export interface Debt {
    user_id: number;
    name: string;
    rappen: number;
    prints: { id: number; title: string; rappen: number }[];
    reminded_at: string | null;
    notifiable: boolean;
    message: string;
}

/** The year that the board shows in its column of paid prints. */
export interface PaidYear {
    year: number;
    years: number[];
    rappen: number;
}

export interface BankAccount {
    iban: string;
    name: string;
    street: string;
    house_number: string;
    zip: string;
    city: string;
}

export interface FilamentStock {
    remaining: number;
    /** What every print that isn't finished yet needs together. */
    queued: number;
    spools: number;
    locations: string[];
}

/** Stock by filament id. It is null when Spoolman can't be reached, and undefined while loading. */
export type Stock = Record<number, FilamentStock> | null;

const statusLabels: Record<PrintStatus, Text> = {
    draft: 'Draft',
    submitted: 'Waiting for review',
    accepted: 'Accepted',
    printing: 'Printing',
    done: 'Ready for pickup',
    collected: 'Picked up',
    declined: 'Declined',
};

export function statusLabel(print: Print, status: PrintStatus = print.status): Text {
    if (print.delivery_address && status === 'done') return 'Ready to send';
    if (print.delivery_address && status === 'collected') return 'Sent';

    return statusLabels[status];
}

/** Whether the print still has to take its filament from the stock. */
export function needsFilament(print: Print): boolean {
    return print.status === 'submitted' || print.status === 'accepted' || print.status === 'printing';
}

export function owed(print: Print): boolean {
    return (print.status === 'done' || print.status === 'collected') && !!print.price_rappen && !print.paid_at;
}

export function aheadText(t: Translate, ahead: number): string {
    if (ahead === 0) return t("You're next");

    return ahead === 1 ? t('1 print is before yours') : t(':count prints are before yours', { count: ahead });
}

export function francs(rappen: number): string {
    return `CHF ${(rappen / 100).toFixed(2)}`;
}

const packagingGrams = 250;

/** What sending this many grams of prints costs, or null when no fee covers it. */
export function deliveryFee(fees: DeliveryFee[], country: string, grams: number): number | null {
    if (grams <= 0) return null;
    const zone = country === 'CH' || country === 'LI' ? 'domestic' : 'abroad';
    const fitting = fees.filter((fee) => fee.zone === zone && fee.max_grams >= grams + packagingGrams);

    return fitting.sort((a, b) => a.max_grams - b.max_grams)[0]?.rappen ?? null;
}

/** The price and delivery of a print as form values, with the usual fee until a price is set. */
export function priceValues(print: Print, fees: DeliveryFee[]): { price: string; delivery: string } {
    const grams = print.filaments?.reduce((sum, filament) => sum + filament.grams, 0) ?? 0;
    const address = print.delivery_address;
    const usual = address && print.price_rappen === null ? deliveryFee(fees, address.country, grams) : null;
    const delivery = print.delivery_rappen ?? usual;

    return {
        price:
            print.price_rappen === null ? '' : ((print.price_rappen - (print.delivery_rappen ?? 0)) / 100).toFixed(2),
        delivery: delivery === null ? '' : (delivery / 100).toFixed(2),
    };
}

/** Matches what the server accepts as a tracking number. */
export const trackingPattern = '[A-Za-z0-9. ]{8,40}';

export function printSlots(print: Print): Slot[] {
    return print.geometry?.slots?.length ? print.geometry.slots : [{ color: '', triangles: 0, share: 1 }];
}

/** Why a print doesn't fit on a printer, or null when it does. */
export function misfit(print: Print, printer: Printer, filamentIds: number[]): 'too big' | 'too many colours' | null {
    const size = print.geometry && (print.geometry.largest?.[0] ? print.geometry.largest : print.geometry.size);
    if (size) {
        const [width, depth] = [Math.max(size[0], size[1]), Math.min(size[0], size[1])];
        const [bedWidth, bedDepth] = [Math.max(printer.width, printer.depth), Math.min(printer.width, printer.depth)];
        if (width > bedWidth || depth > bedDepth || size[2] > printer.height) return 'too big';
    }

    return new Set(filamentIds).size > printer.colors ? 'too many colours' : null;
}

/**
 * How many of a print's filaments are on a printer. Spoolman's locations start with the name of
 * the printer there, like "Snapmaker U1 T2".
 */
export function loadedOn(printer: Printer, filamentIds: number[], stock?: Stock): number {
    const name = printer.name.toLowerCase();

    return [...new Set(filamentIds)].filter((id) =>
        stock?.[id]?.locations.some((location) => `${location.toLowerCase()} `.startsWith(`${name} `)),
    ).length;
}

/** The filaments to load, adding up the grams of colours that share one. */
export function uniqueFilaments(print: Print): (Filament & { grams: number })[] {
    const byId = new Map<number, Filament & { grams: number }>();
    for (const filament of print.filaments ?? []) {
        const seen = byId.get(filament.id);
        byId.set(filament.id, seen ? { ...seen, grams: seen.grams + filament.grams } : filament);
    }

    return [...byId.values()];
}
