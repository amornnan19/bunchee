import { hundredths, satang } from './documents';

/** 7% of the amount before VAT, in integer satang rounded half up, like `previewTotals`. */
export function sevenPercent(amount: string) {
    return satang((hundredths(amount) * 7n + 50n) / 100n);
}

/** Live summary lines of the form: the total with VAT, and what is actually paid or received after withholding. */
export function entryTotals(amount: string, vat: string, withholding: string) {
    const total = hundredths(amount) + hundredths(vat);
    const net = total - hundredths(withholding);

    return {
        total: satang(total),
        net: net < 0n ? '0.00' : satang(net),
    };
}
