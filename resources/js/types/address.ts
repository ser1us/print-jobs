export type AddressKind = 'delivery' | 'billing';

export interface PostalAddress {
    id: number;
    name: string;
    street: string;
    house_number: string;
    zip: string;
    city: string;
    country: string;
}

export interface Address extends PostalAddress {
    kind: AddressKind;
}

export const countries = ['CH', 'LI', 'DE', 'AT', 'FR', 'IT'];

export function countryName(code: string, locale: string): string {
    return new Intl.DisplayNames(locale, { type: 'region' }).of(code) ?? code;
}
