import type { DocumentStatus, DocumentType } from '../types';

export const typeLabels: Record<DocumentType, string> = {
    quotation: 'ใบเสนอราคา',
    invoice: 'ใบแจ้งหนี้',
    receipt: 'ใบเสร็จ',
};

const statusLabels: Record<DocumentType, Record<DocumentStatus, string>> = {
    quotation: { open: 'รออนุมัติ', closed: 'ออกใบแจ้งหนี้แล้ว', void: 'ยกเลิก' },
    invoice: { open: 'รอชำระ', closed: 'ชำระแล้ว', void: 'ยกเลิก' },
    receipt: { open: 'ออกแล้ว', closed: 'ออกแล้ว', void: 'ยกเลิก' },
};

export function statusLabel(type: DocumentType, status: DocumentStatus) {
    return statusLabels[type][status];
}

/** `2026-12-05` becomes `05/12/2569` (Buddhist year). */
export function formatDate(iso: string) {
    const [year, month, day] = iso.split('-');

    return `${day}/${month}/${Number(year) + 543}`;
}

/** `1234.5` becomes `1,234.50`. */
export function formatMoney(amount: string) {
    const [whole, fraction = ''] = amount.split('.');
    const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',');

    return `${grouped}.${fraction.padEnd(2, '0').slice(0, 2)}`;
}

/** Reads text with at most two decimals as an integer of hundredths; anything else counts as zero. */
function hundredths(text: string) {
    const match = /^(\d*)(?:\.(\d{0,2}))?$/.exec(text.trim());
    if (!match || (match[1] === '' && !match[2])) {
        return 0n;
    }

    return BigInt(match[1] || '0') * 100n + BigInt((match[2] ?? '').padEnd(2, '0'));
}

function satang(value: bigint) {
    const text = value.toString().padStart(3, '0');

    return `${text.slice(0, -2)}.${text.slice(-2)}`;
}

export interface PreviewItem {
    quantity: string;
    unit_price: string;
}

/**
 * Live preview of the totals, in integer satang like the server's `Round(quantity × unit_price, 2)`, rounding
 * half up. The server value is what gets stored.
 */
export function previewTotals(items: PreviewItem[], vatRegistered: boolean, vatRate: string) {
    const amounts = items.map((item) => (hundredths(item.quantity) * hundredths(item.unit_price) + 50n) / 100n);
    const subtotal = amounts.reduce((sum, amount) => sum + amount, 0n);
    const vat = vatRegistered ? (subtotal * hundredths(vatRate) + 5000n) / 10000n : 0n;

    return {
        amounts: amounts.map(satang),
        subtotal: satang(subtotal),
        vat: satang(vat),
        total: satang(subtotal + vat),
    };
}
