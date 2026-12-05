import { Link, useForm } from '@inertiajs/react';
import { Fragment, type FormEvent } from 'react';

import Button, { buttonClass } from '../../components/Button';
import Field from '../../components/Field';
import TextareaField from '../../components/TextareaField';
import { formatMoney, previewTotals } from '../../lib/documents';
import type { DocumentType, SalesDocument } from '../../types';

export interface CustomerOption {
    id: number;
    name: string;
}

export interface FormBusiness {
    vat_registered: boolean;
    vat_rate: string;
}

interface Props {
    action: string;
    method: 'post' | 'put';
    type: DocumentType;
    customers: CustomerOption[];
    business: FormBusiness;
    today?: string;
    document?: SalesDocument;
}

interface ItemData {
    description: string;
    quantity: string;
    unit: string;
    unit_price: string;
}

const emptyItem: ItemData = { description: '', quantity: '1', unit: '', unit_price: '' };

const selectClass =
    'min-h-10 w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent aria-invalid:border-danger';

export default function Form({ action, method, type, customers, business, today = '', document }: Props) {
    const { data, setData, transform, post, put, processing, errors } = useForm({
        type,
        customer_id: document ? String(document.customer_id) : '',
        issue_date: document?.issue_date ?? today,
        due_date: document?.due_date ?? '',
        language: document?.language ?? 'th',
        notes: document?.notes ?? '',
        items: document?.items?.length
            ? document.items.map((item) => ({
                  description: item.description,
                  quantity: item.quantity,
                  unit: item.unit ?? '',
                  unit_price: item.unit_price,
              }))
            : [{ ...emptyItem }],
    });
    const totals = previewTotals(data.items, business.vat_registered, business.vat_rate);

    // Amounts and totals are never sent: the server computes them from quantity and unit price.
    transform((form) => ({ ...form, customer_id: Number(form.customer_id) || 0 }));

    function setItem(index: number, field: keyof ItemData, value: string) {
        setData(
            'items',
            data.items.map((item, i) => (i === index ? { ...item, [field]: value } : item)),
        );
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        if (method === 'put') {
            put(action);
        } else {
            post(action);
        }
    }

    return (
        <form onSubmit={submit} className="flex flex-col gap-6">
            <div className="grid gap-4 sm:grid-cols-2">
                <div className="flex flex-col gap-1">
                    <label htmlFor="customer_id" className="text-sm font-medium text-slate-700">
                        ลูกค้า
                    </label>
                    <select
                        id="customer_id"
                        name="customer_id"
                        value={data.customer_id}
                        onChange={(event) => setData('customer_id', event.target.value)}
                        aria-invalid={errors.customer_id ? true : undefined}
                        aria-describedby={errors.customer_id ? 'customer_id-error' : undefined}
                        required
                        className={selectClass}
                    >
                        <option value="">เลือกลูกค้า</option>
                        {customers.map((customer) => (
                            <option key={customer.id} value={customer.id}>
                                {customer.name}
                            </option>
                        ))}
                    </select>
                    {errors.customer_id && (
                        <p id="customer_id-error" className="text-sm text-danger">
                            {errors.customer_id}
                        </p>
                    )}
                    <Link href="/customers/create" className="text-sm text-accent hover:underline">
                        เพิ่มลูกค้า
                    </Link>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="language" className="text-sm font-medium text-slate-700">
                        ภาษาเอกสาร
                    </label>
                    <select
                        id="language"
                        name="language"
                        value={data.language}
                        onChange={(event) => setData('language', event.target.value as 'th' | 'en')}
                        className={selectClass}
                    >
                        <option value="th">ไทย</option>
                        <option value="en">English</option>
                    </select>
                </div>
                <Field
                    name="issue_date"
                    label="วันที่"
                    type="date"
                    value={data.issue_date}
                    onChange={(event) => setData('issue_date', event.target.value)}
                    required
                    error={errors.issue_date}
                />
                {type !== 'receipt' && (
                    <Field
                        name="due_date"
                        label={type === 'quotation' ? 'ยืนราคาถึง' : 'ครบกำหนด'}
                        type="date"
                        value={data.due_date}
                        onChange={(event) => setData('due_date', event.target.value)}
                        error={errors.due_date}
                    />
                )}
            </div>

            <div className="flex flex-col gap-2">
                {errors.items && <p className="text-sm text-danger">{errors.items}</p>}
                <div className="overflow-x-auto rounded-md border border-slate-200 bg-white">
                    <table className="block w-full text-left text-sm sm:table sm:min-w-[44rem]">
                        <thead className="hidden border-b border-slate-200 bg-slate-50 text-slate-600 sm:table-header-group">
                            <tr>
                                <th className="px-3 py-2 font-medium">รายการ</th>
                                <th className="w-24 px-3 py-2 font-medium">จำนวน</th>
                                <th className="w-24 px-3 py-2 font-medium">หน่วย</th>
                                <th className="w-32 px-3 py-2 font-medium">ราคาต่อหน่วย</th>
                                <th className="w-32 px-3 py-2 text-right font-medium">จำนวนเงิน</th>
                                <th className="w-16 px-3 py-2" />
                            </tr>
                        </thead>
                        <tbody className="block divide-y divide-slate-100 sm:table-row-group">
                            {data.items.map((item, index) => {
                                const messages = itemMessages(errors, index);

                                return (
                                    <Fragment key={index}>
                                        <tr className="grid grid-cols-3 items-end gap-x-2 gap-y-3 p-3 align-top sm:table-row sm:p-0">
                                            <td className="col-span-3 sm:table-cell sm:px-3 sm:py-2">
                                                <ItemInput
                                                    index={index}
                                                    field="description"
                                                    label="รายการ"
                                                    value={item.description}
                                                    onChange={(value) => setItem(index, 'description', value)}
                                                    invalid={hasError(errors, index, 'description')}
                                                />
                                            </td>
                                            <td className="sm:table-cell sm:px-3 sm:py-2">
                                                <ItemInput
                                                    index={index}
                                                    field="quantity"
                                                    label="จำนวน"
                                                    inputMode="decimal"
                                                    value={item.quantity}
                                                    onChange={(value) => setItem(index, 'quantity', value)}
                                                    invalid={hasError(errors, index, 'quantity')}
                                                />
                                            </td>
                                            <td className="sm:table-cell sm:px-3 sm:py-2">
                                                <ItemInput
                                                    index={index}
                                                    field="unit"
                                                    label="หน่วย"
                                                    value={item.unit}
                                                    onChange={(value) => setItem(index, 'unit', value)}
                                                    invalid={hasError(errors, index, 'unit')}
                                                />
                                            </td>
                                            <td className="sm:table-cell sm:px-3 sm:py-2">
                                                <ItemInput
                                                    index={index}
                                                    field="unit_price"
                                                    label="ราคาต่อหน่วย"
                                                    inputMode="decimal"
                                                    value={item.unit_price}
                                                    onChange={(value) => setItem(index, 'unit_price', value)}
                                                    invalid={hasError(errors, index, 'unit_price')}
                                                />
                                            </td>
                                            <td className="col-span-2 flex items-baseline justify-between gap-2 text-slate-900 tabular-nums sm:table-cell sm:px-3 sm:py-4 sm:text-right">
                                                <span className="text-slate-600 sm:hidden">จำนวนเงิน</span>
                                                <span className="whitespace-nowrap">
                                                    {formatMoney(totals.amounts[index])}
                                                </span>
                                            </td>
                                            <td className="flex justify-end sm:table-cell sm:px-3 sm:py-2">
                                                <Button
                                                    variant="secondary"
                                                    className="min-h-8 px-3 py-1"
                                                    disabled={data.items.length === 1}
                                                    onClick={() =>
                                                        setData(
                                                            'items',
                                                            data.items.filter((_, i) => i !== index),
                                                        )
                                                    }
                                                >
                                                    ลบ
                                                </Button>
                                            </td>
                                        </tr>
                                        {messages.length > 0 && (
                                            <tr className="block px-3 pb-3 sm:table-row sm:p-0">
                                                <td colSpan={6} className="block sm:table-cell sm:px-3 sm:pb-2">
                                                    <p id={`items-${index}-errors`} className="text-sm text-danger">
                                                        {messages.join(' ')}
                                                    </p>
                                                </td>
                                            </tr>
                                        )}
                                    </Fragment>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
                <div>
                    <Button
                        variant="secondary"
                        disabled={data.items.length >= 100}
                        onClick={() => setData('items', [...data.items, { ...emptyItem }])}
                    >
                        เพิ่มรายการ
                    </Button>
                </div>
            </div>

            <dl className="ml-auto grid w-full max-w-xs grid-cols-2 gap-x-4 gap-y-1 text-sm">
                <dt className="text-slate-600">รวมเป็นเงิน</dt>
                <dd className="text-right tabular-nums">{formatMoney(totals.subtotal)}</dd>
                {business.vat_registered && (
                    <>
                        <dt className="text-slate-600">ภาษีมูลค่าเพิ่ม 7%</dt>
                        <dd className="text-right tabular-nums">{formatMoney(totals.vat)}</dd>
                    </>
                )}
                <dt className="font-bold text-slate-900">จำนวนเงินรวมทั้งสิ้น</dt>
                <dd className="text-right font-bold tabular-nums text-slate-900">{formatMoney(totals.total)}</dd>
            </dl>

            <TextareaField
                name="notes"
                label="หมายเหตุ"
                value={data.notes}
                onChange={(event) => setData('notes', event.target.value)}
                error={errors.notes}
            />

            <div className="flex items-center gap-2">
                <Button type="submit" disabled={processing}>
                    บันทึก
                </Button>
                <Link href={document ? `/documents/${document.id}` : '/documents'} className={buttonClass('secondary')}>
                    ยกเลิก
                </Link>
            </div>
        </form>
    );
}

const itemFields = ['description', 'quantity', 'unit', 'unit_price'] as const;

type ItemField = (typeof itemFields)[number];

function itemError(errors: Record<string, string>, index: number, field: ItemField) {
    return errors[`items.${index}.${field}`];
}

function hasError(errors: Record<string, string>, index: number, field: ItemField) {
    return Boolean(itemError(errors, index, field));
}

/** What is wrong with one item, without the `items.N.` path the server puts in each message. */
function itemMessages(errors: Record<string, string>, index: number) {
    const messages = itemFields
        .map((field) => itemError(errors, index, field))
        .filter((message): message is string => Boolean(message))
        .map((message) => message.replace(/items\.\d+\./, ''));

    return [...new Set(messages)];
}

interface ItemInputProps {
    index: number;
    field: ItemField;
    label: string;
    value: string;
    onChange: (value: string) => void;
    invalid?: boolean;
    inputMode?: 'decimal';
}

/** From `sm` up the table header names the column, so the label is for screen readers only. */
function ItemInput({ index, field, label, value, onChange, invalid, inputMode }: ItemInputProps) {
    const name = `items.${index}.${field}`;

    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={name} className="text-xs text-slate-600 sm:sr-only">
                {label}
            </label>
            <input
                id={name}
                name={name}
                inputMode={inputMode}
                value={value}
                onChange={(event) => onChange(event.target.value)}
                aria-invalid={invalid ? true : undefined}
                aria-describedby={invalid ? `items-${index}-errors` : undefined}
                className="min-h-10 w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent aria-invalid:border-danger"
            />
        </div>
    );
}
