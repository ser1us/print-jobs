import type { Text, Translate } from '../lang';
import type { PostalAddress } from './address';

export type PrintStatus =
    | 'draft'
    | 'submitted'
    | 'quoted'
    | 'accepted'
    | 'printing'
    | 'done'
    | 'collected'
    | 'declined';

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
    /** A colour for each slot when the customer left the filaments to the admins. */
    color_wishes: string[] | null;
    /** What the customer picked, when an admin prints with something else. */
    requested_filaments: (Filament & { grams: number })[] | null;
    printer_id: number | null;
    estimate_rappen: number | null;
    /** All that the customer pays, with the delivery. */
    price_rappen: number | null;
    delivery_rappen: number | null;
    decline_reason: string | null;
    /** The day the customer wishes for, like 2027-01-31. */
    needed_by: string | null;
    /** Whether the customer wants to accept the price before anything is printed. */
    quote_requested: boolean;
    quote_accepted_rappen: number | null;
    /** Whether the customer turned the price down, and not an admin the print. */
    quote_declined: boolean;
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
    quoted: 'Quote sent',
    accepted: 'Accepted',
    printing: 'Printing',
    done: 'Ready for pickup',
    collected: 'Picked up',
    declined: 'Declined',
};

export function statusLabel(print: Print, status: PrintStatus = print.status): Text {
    if (print.delivery_address && status === 'done') return 'Ready to send';
    if (print.delivery_address && status === 'collected') return 'Sent';

    if (print.quote_declined && status === 'declined') return 'Quote turned down';

    return statusLabels[status];
}

/** Whether the print still has to take its filament from the stock. */
export function needsFilament(print: Print): boolean {
    return ['submitted', 'quoted', 'accepted', 'printing'].includes(print.status);
}

/** Whether the customer can still take the print back. The server decides the same. */
export function canDelete(print: Print): boolean {
    return ['draft', 'submitted', 'quoted', 'declined'].includes(print.status) && !print.paid_at;
}

export function owed(print: Print): boolean {
    return (print.status === 'done' || print.status === 'collected') && !!print.price_rappen && !print.paid_at;
}

export function aheadText(t: Translate, ahead: number): string {
    if (ahead === 0) return t("You're next");

    return ahead === 1 ? t('1 print is before yours') : t(':count prints are before yours', { count: ahead });
}

/** Today as it's written in a date input, in the visitor's time zone. */
export function today(): string {
    const now = new Date();

    return new Date(now.getTime() - now.getTimezoneOffset() * 60_000).toISOString().slice(0, 10);
}

export function longDate(day: string, locale: string): string {
    return new Date(`${day}T00:00`).toLocaleDateString(locale === 'de' ? 'de-CH' : 'en-GB', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
    });
}

const soonDays = 3;

/** How pressing the wished day is, while the print isn't finished. */
export function urgency(print: Print): 'late' | 'soon' | null {
    if (!print.needed_by || !needsFilament(print)) return null;
    const days = (Date.parse(print.needed_by) - Date.parse(today())) / 86_400_000;
    if (days < 0) return 'late';

    return days <= soonDays ? 'soon' : null;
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

/** Whether the filaments are only a suggestion that no admin has checked yet. */
export function onlyColors(print: Print): boolean {
    return print.color_wishes !== null && (print.status === 'draft' || print.status === 'submitted');
}

/** The colours that the customer asked for in each slot, unless the print uses just what they picked. */
export function requestedColors(print: Print): string[][] | null {
    return (
        print.color_wishes?.map((color) => [color]) ??
        print.requested_filaments?.map((filament) => filament.colors) ??
        null
    );
}

/** One colour for each slot of the model. */
export function shownColors(print: Print): string[] {
    if (onlyColors(print)) return print.color_wishes ?? [];

    return print.filaments?.flatMap((filament) => filament.colors.slice(0, 1)) ?? [];
}

/** The filaments to load, adding up the grams of colours that share one. */
export function uniqueFilaments(filaments: Print['filaments']): (Filament & { grams: number })[] {
    const byId = new Map<number, Filament & { grams: number }>();
    for (const filament of filaments ?? []) {
        const seen = byId.get(filament.id);
        byId.set(filament.id, seen ? { ...seen, grams: seen.grams + filament.grams } : filament);
    }

    return [...byId.values()];
}
