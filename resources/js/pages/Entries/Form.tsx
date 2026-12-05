import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import Button, { buttonClass } from '../../components/Button';
import Field from '../../components/Field';
import { formatMoney } from '../../lib/documents';
import { entryTotals, sevenPercent } from '../../lib/entries';
import type { Category, EntryKind, LedgerEntry } from '../../types';

interface Props {
    action: string;
    method: 'post' | 'put';
    kind: EntryKind;
    categories: Category[];
    today?: string;
    entry?: LedgerEntry;
}

const selectClass =
    'min-h-10 w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent aria-invalid:border-danger';

/** A stored `0.00` is shown as an empty input; the server reads blank as zero. */
function zeroAsBlank(amount?: string) {
    return amount && Number(amount) !== 0 ? amount : '';
}

export default function Form({ action, method, kind, categories, today = '', entry }: Props) {
    const { data, setData, transform, post, put, processing, progress, errors, setError, clearErrors } = useForm({
        kind,
        category_id: entry ? String(entry.category_id) : '',
        entry_date: entry?.entry_date ?? today,
        description: entry?.description ?? '',
        counterparty: entry?.counterparty ?? '',
        counterparty_tax_id: entry?.counterparty_tax_id ?? '',
        amount: entry?.amount ?? '',
        vat_amount: zeroAsBlank(entry?.vat_amount),
        withholding_amount: zeroAsBlank(entry?.withholding_amount),
        attachment: null as File | null,
        remove_attachment: false,
    });
    const totals = entryTotals(data.amount, data.vat_amount, data.withholding_amount);
    const expense = kind === 'expense';

    // The total is never sent: the server computes it from the amount and the VAT.
    transform((form) => ({ ...form, category_id: Number(form.category_id) || 0 }));

    function submit(event: FormEvent) {
        event.preventDefault();
        if (method === 'put') {
            put(action);
        } else {
            post(action);
        }
    }

    return (
        <form onSubmit={submit} className="flex max-w-xl flex-col gap-4">
            <Field
                name="entry_date"
                label="วันที่"
                type="date"
                value={data.entry_date}
                max={today || undefined}
                onChange={(event) => setData('entry_date', event.target.value)}
                required
                error={errors.entry_date}
            />
            <div className="flex flex-col gap-1">
                <label htmlFor="category_id" className="text-sm font-medium text-slate-700">
                    หมวดหมู่
                </label>
                <select
                    id="category_id"
                    name="category_id"
                    value={data.category_id}
                    onChange={(event) => setData('category_id', event.target.value)}
                    aria-invalid={errors.category_id ? true : undefined}
                    aria-describedby={errors.category_id ? 'category_id-error' : undefined}
                    required
                    className={selectClass}
                >
                    <option value="">เลือกหมวดหมู่</option>
                    {categories.map((category) => (
                        <option key={category.id} value={category.id}>
                            {category.name}
                        </option>
                    ))}
                </select>
                {errors.category_id && (
                    <p id="category_id-error" className="text-sm text-danger">
                        {errors.category_id}
                    </p>
                )}
                <Link href="/categories" className="text-sm text-accent hover:underline">
                    จัดการหมวดหมู่
                </Link>
            </div>
            <Field
                name="description"
                label="รายละเอียด"
                value={data.description}
                onChange={(event) => setData('description', event.target.value)}
                required
                error={errors.description}
            />
            <Field
                name="counterparty"
                label={expense ? 'ผู้ขาย / ผู้รับเงิน' : 'ผู้จ่ายเงิน'}
                value={data.counterparty}
                onChange={(event) => setData('counterparty', event.target.value)}
                error={errors.counterparty}
            />
            <Field
                name="counterparty_tax_id"
                label="เลขประจำตัวผู้เสียภาษี (13 หลัก)"
                value={data.counterparty_tax_id}
                onChange={(event) => setData('counterparty_tax_id', event.target.value)}
                inputMode="numeric"
                maxLength={13}
                error={errors.counterparty_tax_id}
            />
            <Field
                name="amount"
                label="ยอดก่อน VAT"
                value={data.amount}
                onChange={(event) => setData('amount', event.target.value)}
                inputMode="decimal"
                required
                error={errors.amount}
            />
            <div className="flex items-start gap-2">
                <div className="min-w-0 flex-1">
                    <Field
                        name="vat_amount"
                        label="VAT"
                        value={data.vat_amount}
                        onChange={(event) => setData('vat_amount', event.target.value)}
                        inputMode="decimal"
                        error={errors.vat_amount}
                    />
                </div>
                <Button
                    variant="secondary"
                    className="mt-6"
                    onClick={() => setData('vat_amount', sevenPercent(data.amount))}
                >
                    คิด 7%
                </Button>
            </div>
            <Field
                name="withholding_amount"
                label="ภาษีหัก ณ ที่จ่าย"
                value={data.withholding_amount}
                onChange={(event) => setData('withholding_amount', event.target.value)}
                inputMode="decimal"
                error={errors.withholding_amount}
            />
            <div className="flex flex-col gap-1">
                <label htmlFor="attachment" className="text-sm font-medium text-slate-700">
                    ไฟล์แนบ (รูปหรือ PDF ไม่เกิน 10 MB)
                </label>
                <input
                    id="attachment"
                    name="attachment"
                    type="file"
                    accept="image/jpeg,image/png,image/webp,application/pdf"
                    onChange={(event) => {
                        const file = event.target.files?.[0] ?? null;
                        if (file && file.size > 10 * 1024 * 1024) {
                            event.target.value = '';
                            setData('attachment', null);
                            setError('attachment', 'ไฟล์ใหญ่เกิน 10 MB');

                            return;
                        }
                        clearErrors('attachment');
                        setData('attachment', file);
                    }}
                    aria-invalid={errors.attachment ? true : undefined}
                    aria-describedby={errors.attachment ? 'attachment-error' : undefined}
                    className="w-full text-sm text-slate-700 file:mr-3 file:min-h-10 file:rounded-md file:border file:border-slate-300 file:bg-white file:px-3 file:py-2 file:text-base file:text-slate-900"
                />
                {errors.attachment && (
                    <p id="attachment-error" className="text-sm text-danger">
                        {errors.attachment}
                    </p>
                )}
                {progress && (
                    <progress value={progress.percentage} max="100" className="w-full">
                        {progress.percentage}%
                    </progress>
                )}
                {entry?.has_attachment && (
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
                        <a
                            href={`/entries/${entry.id}/attachment`}
                            target="_blank"
                            rel="noreferrer"
                            className="break-all text-accent hover:underline"
                        >
                            เปิดไฟล์แนบ
                        </a>
                        <span className="break-all text-slate-600">{entry.attachment_name}</span>
                        <label className="flex items-center gap-2 text-slate-700">
                            <input
                                type="checkbox"
                                checked={data.remove_attachment}
                                onChange={(event) => setData('remove_attachment', event.target.checked)}
                            />
                            ลบไฟล์แนบ
                        </label>
                    </div>
                )}
            </div>
            <dl className="flex flex-col gap-1 rounded-md border border-slate-200 bg-white px-4 py-3 text-sm">
                <div className="flex justify-between gap-4">
                    <dt className="text-slate-600">ยอดรวม (รวม VAT)</dt>
                    <dd className="whitespace-nowrap tabular-nums text-slate-900">{formatMoney(totals.total)}</dd>
                </div>
                <div className="flex justify-between gap-4">
                    <dt className="text-slate-600">{expense ? 'ยอดจ่ายจริง' : 'ยอดรับจริง'}</dt>
                    <dd className="font-medium whitespace-nowrap tabular-nums text-slate-900">
                        {formatMoney(totals.net)}
                    </dd>
                </div>
            </dl>
            <div className="flex items-center gap-2">
                <Button type="submit" disabled={processing}>
                    บันทึก
                </Button>
                <Link href="/entries" className={buttonClass('secondary')}>
                    ยกเลิก
                </Link>
            </div>
        </form>
    );
}
