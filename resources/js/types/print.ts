import type { Text } from '../lang';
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
    id: string;
    name: string;
    size: Size;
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
    printer: string | null;
    estimate_rappen: number | null;
    price_rappen: number | null;
    decline_reason: string | null;
    /** Null when the customer picks the print up. */
    delivery_address: PostalAddress | null;
    billing_address: PostalAddress | null;
    paid_at: string | null;
    user?: { name: string; email: string };
    /** Only in lists. */
    comments_count?: number;
}

export interface Comment {
    id: number;
    body: string;
    created_at: string;
    author: string;
    staff: boolean;
    mine: boolean;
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

export function francs(rappen: number): string {
    return `CHF ${(rappen / 100).toFixed(2)}`;
}

export function printSlots(print: Print): Slot[] {
    return print.geometry?.slots?.length ? print.geometry.slots : [{ color: '', triangles: 0, share: 1 }];
}

/** Why a print doesn't fit on a printer, or null when it does. */
export function misfit(print: Print, printer: Printer, filamentIds: number[]): 'too big' | 'too many colours' | null {
    const size = print.geometry && (print.geometry.largest?.[0] ? print.geometry.largest : print.geometry.size);
    if (size) {
        const [width, depth] = [Math.max(size[0], size[1]), Math.min(size[0], size[1])];
        const [bedWidth, bedDepth] = [
            Math.max(printer.size[0], printer.size[1]),
            Math.min(printer.size[0], printer.size[1]),
        ];
        if (width > bedWidth || depth > bedDepth || size[2] > printer.size[2]) return 'too big';
    }

    return new Set(filamentIds).size > printer.colors ? 'too many colours' : null;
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
