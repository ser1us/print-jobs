import { useEffect, useState } from 'react';
import { SwissQRCode } from 'swissqrbill/svg';
import { formatIBAN } from 'swissqrbill/utils';
import { Rich, useT } from '../lang';
import type { PostalAddress } from '../types/address';
import { francs, type BankAccount } from '../types/print';

interface Props {
    printId: number;
    rappen: number;
    account: BankAccount;
    payer: PostalAddress | null;
    admin: boolean;
}

const pixels = 1100;
const margin = 100;

interface Bill {
    rappen: number;
    message: string;
    account: BankAccount;
    payer: PostalAddress | null;
}

/** Draws the code as a PNG, because banking apps can open a saved picture but not an SVG. */
async function draw({ rappen, message, account, payer }: Bill): Promise<string> {
    const code = new SwissQRCode({
        currency: 'CHF',
        amount: rappen / 100,
        message,
        creditor: {
            account: account.iban,
            name: account.name,
            address: account.street,
            buildingNumber: account.house_number || undefined,
            zip: account.zip,
            city: account.city,
            country: 'CH',
        },
        debtor: payer
            ? {
                  name: payer.name,
                  address: payer.street,
                  buildingNumber: payer.house_number || undefined,
                  zip: payer.zip,
                  city: payer.city,
                  country: payer.country,
              }
            : undefined,
    });
    code.element.setAttribute('shape-rendering', 'crispEdges');

    const image = new Image();
    image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(code.toString())}`;
    await image.decode();

    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = pixels;
    const context = canvas.getContext('2d')!;
    context.fillStyle = 'white';
    context.fillRect(0, 0, pixels, pixels);
    context.drawImage(image, margin, margin, pixels - 2 * margin, pixels - 2 * margin);

    return canvas.toDataURL('image/png');
}

export default function QrBill({ printId, rappen, account, payer, admin }: Props) {
    const t = useT();
    const message = t('Print :id', { id: printId });
    const [picture, setPicture] = useState('');
    const [problem, setProblem] = useState('');
    const { iban, name, street, house_number, zip, city } = account;
    // The page refreshes itself, so compare the content and not the object.
    const payerJson = JSON.stringify(payer);

    useEffect(() => {
        let current = true;
        const bill = { rappen, message, account: { iban, name, street, house_number, zip, city } };
        // The payer is optional on a QR-bill, so an address it can't hold mustn't stop the payment.
        const debtor = JSON.parse(payerJson) as PostalAddress | null;
        const drawn = draw({ ...bill, payer: debtor }).catch((error: Error) => {
            if (!debtor) throw error;
            return draw({ ...bill, payer: null });
        });
        drawn.then(
            (url) => {
                if (!current) return;
                setPicture(url);
                setProblem('');
            },
            (error: Error) => current && setProblem(error.message),
        );

        return () => {
            current = false;
        };
    }, [message, rappen, iban, name, street, house_number, zip, city, payerJson]);

    if (problem) {
        return admin ? (
            <p role="alert" className="text-red-700">
                {t("The QR code can't be made. Check the PAYMENT_ values in .env.")} {problem}
            </p>
        ) : null;
    }
    if (!picture) return <p className="text-stone-600">{t('Making the QR code…')}</p>;

    return (
        <div className="flex flex-col gap-3 border-t border-stone-300 pt-4">
            <p>{t('Or scan this QR-bill with your banking app. The amount and message are filled in.')}</p>
            <img
                src={picture}
                alt={t('Swiss QR-bill for :price', { price: francs(rappen) })}
                className="w-64 max-w-full self-center rounded-md"
            />
            <p className="text-stone-600">
                <Rich
                    text="On your phone? :link and open it in your banking app, or pay by hand:"
                    values={{
                        link: (
                            <a
                                href={picture}
                                download={`print-${printId}-qr-bill.png`}
                                className="text-teal-800 underline"
                            >
                                {t('Save the picture')}
                            </a>
                        ),
                    }}
                />
            </p>
            <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
                <dt className="text-stone-600">IBAN</dt>
                <dd className="tabular-nums">{formatIBAN(iban)}</dd>
                <dt className="text-stone-600">{t('Name')}</dt>
                <dd>
                    {name}, {street} {house_number}, {zip} {city}
                </dd>
                <dt className="text-stone-600">{t('Message')}</dt>
                <dd>{message}</dd>
            </dl>
        </div>
    );
}
