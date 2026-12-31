import type { FilamentOption } from './types/print';

type Lab = [number, number, number];

/** How far colours can be apart and still look the same in a list. */
const sameColor = 0.04;

/** How far the closest filament can be from the wish before the customer should know. */
const similarColor = 0.1;

/** Converts #rrggbb to OKLab, where distances match what people see. */
function lab(hex: string): Lab {
    const [r, g, b] = [1, 3, 5].map((start) => {
        const value = parseInt(hex.slice(start, start + 2), 16) / 255;

        return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
    });
    const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
    const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
    const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);

    return [
        0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
        1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
        0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s,
    ];
}

function distance(a: string, b: string): number {
    const [first, second] = [lab(a), lab(b)];

    return Math.hypot(...first.map((value, index) => value - second[index]));
}

/** Whether a filament has one colour. The others are only in the advanced list. */
function isPlain(filament: FilamentOption): boolean {
    return filament.colors.length === 1;
}

function isPla(filament: FilamentOption): boolean {
    return /^pla\+?$/i.test(filament.material);
}

/** PLA suits most prints, and after that the filament with the most left. */
function byPreference(a: FilamentOption, b: FilamentOption): number {
    const pla = Number(isPla(b)) - Number(isPla(a));

    return pla || b.remaining - b.queued - (a.remaining - a.queued);
}

export interface ColorOption {
    color: string;
    name: string;
}

/** A colour that the customer already got, with the title of the print. */
export interface EarlierColor extends ColorOption {
    print: string;
}

/** The colours in stock, without the ones that look alike. Greys come first, then the rainbow. */
export function colorOptions(filaments: FilamentOption[]): ColorOption[] {
    const options: ColorOption[] = [];
    for (const filament of filaments.filter(isPlain).sort(byPreference)) {
        const color = filament.colors[0].toLowerCase();
        if (options.every((option) => distance(option.color, color) > sameColor)) {
            options.push({ color, name: filament.name });
        }
    }
    const order = ({ color }: ColorOption) => {
        const [lightness, a, b] = lab(color);

        return Math.hypot(a, b) < 0.03 ? lightness - 10 : (Math.atan2(b, a) + 2 * Math.PI) % (2 * Math.PI);
    };

    return options.sort((a, b) => order(a) - order(b));
}

/** The filament to suggest for a colour. An admin can still pick another one. */
export function closestFilament(filaments: FilamentOption[], color: string): FilamentOption | undefined {
    if (!color) return undefined;
    const plain = filaments.filter(isPlain);
    const distances = new Map(plain.map((filament) => [filament.id, distance(filament.colors[0], color)]));
    const closest = Math.min(...distances.values());

    return plain.filter(({ id }) => distances.get(id)! <= closest + sameColor).sort(byPreference)[0] ?? filaments[0];
}

export function isInStock(filaments: FilamentOption[], color: string): boolean {
    return filaments.some((filament) => isPlain(filament) && distance(filament.colors[0], color) <= similarColor);
}
