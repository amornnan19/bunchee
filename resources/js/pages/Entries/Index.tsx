import { Form, Link } from '@inertiajs/react';

import Button, { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import { formatDate, formatMoney } from '../../lib/documents';
import type { Category, LedgerEntry, Paginated } from '../../types';

interface Props {
    entries: Paginated<LedgerEntry>;
    filters: { kind: string; month: string; category_id: number };
    categories: Category[];
}

const tabs = [
    { kind: '', label: 'ทั้งหมด' },
    { kind: 'expense', label: 'รายจ่าย' },
    { kind: 'income', label: 'รายรับอื่น' },
];

const fieldClass =
    'min-h-10 rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent';

export default function Index({ entries, filters, categories }: Props) {
    const kindQuery = (kind: string) => {
        const query = new URLSearchParams();
        if (kind) query.set('kind', kind);
        if (filters.month) query.set('month', filters.month);
        const q = query.toString();

        return q ? `/entries?${q}` : '/entries';
    };

    return (
        <AppLayout>
            <PageHeader title="รายรับ-รายจ่าย">
                <Link href="/entries/create?kind=expense" className={buttonClass()}>
                    บันทึกรายจ่าย
                </Link>
                <Link href="/entries/create?kind=income" className={buttonClass('secondary')}>
                    บันทึกรายรับ
                </Link>
                <Link href="/categories" className={buttonClass('secondary')}>
                    จัดการหมวดหมู่
                </Link>
            </PageHeader>
            <nav aria-label="ประเภทรายการ" className="mb-4 flex flex-wrap gap-2">
                {tabs.map((tab) => (
                    <Link
                        key={tab.kind}
                        href={kindQuery(tab.kind)}
                        aria-current={filters.kind === tab.kind ? 'page' : undefined}
                        className="rounded-md border border-slate-300 bg-white px-3 py-1 text-sm text-slate-700 hover:bg-slate-50 aria-[current=page]:border-accent aria-[current=page]:font-medium aria-[current=page]:text-accent"
                    >
                        {tab.label}
                    </Link>
                ))}
            </nav>
            <Form action="/entries" method="get" className="mb-4 flex flex-wrap items-center gap-2">
                {filters.kind && <input type="hidden" name="kind" value={filters.kind} />}
                <label className="flex items-center gap-2 text-sm text-slate-700">
                    เดือน
                    <input type="month" name="month" defaultValue={filters.month} className={fieldClass} />
                </label>
                <label className="flex min-w-0 items-center gap-2 text-sm text-slate-700">
                    หมวดหมู่
                    <select
                        name="category_id"
                        defaultValue={filters.category_id ? String(filters.category_id) : ''}
                        className={`${fieldClass} max-w-56 min-w-0`}
                    >
                        <option value="">ทุกหมวดหมู่</option>
                        {categories
                            .filter((category) => !filters.kind || category.kind === filters.kind)
                            .map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.name}
                                </option>
                            ))}
                    </select>
                </label>
                <Button type="submit" variant="secondary">
                    กรอง
                </Button>
            </Form>
            {filters.kind === 'income' && (
                <p className="mb-4 text-sm text-slate-600">
                    รายรับจากใบเสร็จนับอัตโนมัติ ดูได้ที่
                    <Link href="/summary" className="text-accent hover:underline">
                        หน้าสรุป
                    </Link>
                </p>
            )}
            {entries.data.length === 0 ? (
                <p className="rounded-md border border-slate-200 bg-white px-4 py-8 text-center text-slate-600">
                    {filters.month || filters.category_id ? 'ไม่พบรายการตามตัวกรอง' : 'ยังไม่มีรายการ'}
                </p>
            ) : (
                <div className="overflow-x-auto rounded-md border border-slate-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                            <tr>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">วันที่</th>
                                <th className="px-3 py-2 font-medium sm:px-4">รายการ</th>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">คู่ค้า</th>
                                <th className="px-3 py-2 text-right font-medium sm:px-4">ยอดรวม (รวม VAT)</th>
                                <th className="px-3 py-2 sm:px-4" />
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {entries.data.map((entry) => {
                                const income = entry.kind === 'income';

                                return (
                                    <tr key={entry.id}>
                                        <td className="hidden px-4 py-2 whitespace-nowrap sm:table-cell">
                                            {formatDate(entry.entry_date)}
                                        </td>
                                        <td className="min-w-32 px-3 py-2 sm:px-4">
                                            <span className="block wrap-anywhere text-slate-900">
                                                {entry.description}
                                            </span>
                                            <span className="block text-xs wrap-anywhere text-slate-600">
                                                {entry.category?.name}
                                                {entry.has_attachment && (
                                                    <>
                                                        {' · '}
                                                        <a
                                                            href={`/entries/${entry.id}/attachment`}
                                                            target="_blank"
                                                            rel="noreferrer"
                                                            className="text-accent hover:underline"
                                                        >
                                                            แนบ
                                                        </a>
                                                    </>
                                                )}
                                            </span>
                                            <span className="block text-xs text-slate-600 sm:hidden">
                                                {formatDate(entry.entry_date)}
                                            </span>
                                        </td>
                                        <td className="hidden px-4 py-2 wrap-anywhere text-slate-600 sm:table-cell">
                                            {entry.counterparty}
                                        </td>
                                        <td className="px-3 py-2 text-right sm:px-4">
                                            <span
                                                className={`block whitespace-nowrap tabular-nums ${income ? 'text-teal-700' : 'text-slate-900'}`}
                                            >
                                                {income ? '+' : '−'}
                                                {formatMoney(entry.total)}
                                            </span>
                                        </td>
                                        <td className="px-3 py-2 sm:px-4">
                                            <div className="flex flex-wrap justify-end gap-2 sm:flex-nowrap">
                                                <Link
                                                    href={`/entries/${entry.id}/edit`}
                                                    className={buttonClass('secondary', 'min-h-8 px-3 py-1')}
                                                >
                                                    แก้ไข
                                                </Link>
                                                <Link
                                                    href={`/entries/${entry.id}`}
                                                    method="delete"
                                                    as="button"
                                                    onBefore={() => confirm('ลบรายการนี้?')}
                                                    className={buttonClass('dangerOutline', 'min-h-8 px-3 py-1')}
                                                >
                                                    ลบ
                                                </Link>
                                            </div>
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination links={entries.links} />
        </AppLayout>
    );
}
