import { Link } from '@inertiajs/react';

import PageHeader from '../components/PageHeader';
import AppLayout from '../layouts/AppLayout';
import { formatMoney, hundredths, satang } from '../lib/documents';
import type { MonthSummary } from '../types';

interface Props {
    year: number;
    months: MonthSummary[];
    totals: MonthSummary;
    years: number[];
}

const monthNames = [
    'มกราคม',
    'กุมภาพันธ์',
    'มีนาคม',
    'เมษายน',
    'พฤษภาคม',
    'มิถุนายน',
    'กรกฎาคม',
    'สิงหาคม',
    'กันยายน',
    'ตุลาคม',
    'พฤศจิกายน',
    'ธันวาคม',
];

const shortMonthNames = [
    'ม.ค.',
    'ก.พ.',
    'มี.ค.',
    'เม.ย.',
    'พ.ค.',
    'มิ.ย.',
    'ก.ค.',
    'ส.ค.',
    'ก.ย.',
    'ต.ค.',
    'พ.ย.',
    'ธ.ค.',
];

const money = 'px-1.5 py-2 text-right text-xs whitespace-nowrap tabular-nums sm:px-4 sm:text-sm';

function Net({ amount }: { amount: string }) {
    return <span className={amount.startsWith('-') ? 'text-danger' : undefined}>{formatMoney(amount)}</span>;
}

function income(row: MonthSummary) {
    return satang(hundredths(row.receipts) + hundredths(row.other_income));
}

export default function Summary({ year, months, totals, years }: Props) {
    return (
        <AppLayout>
            <PageHeader title="สรุปรายรับ-รายจ่าย" />
            <nav aria-label="ปี" className="mb-4 flex flex-wrap gap-2">
                {years.map((y) => (
                    <Link
                        key={y}
                        href={`/summary?year=${y}`}
                        aria-current={y === year ? 'page' : undefined}
                        className="rounded-md border border-slate-300 bg-white px-3 py-1 text-sm text-slate-700 hover:bg-slate-50 aria-[current=page]:border-accent aria-[current=page]:font-medium aria-[current=page]:text-accent"
                    >
                        ปี {y + 543}
                    </Link>
                ))}
            </nav>
            <div className="overflow-x-auto rounded-md border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                        <tr>
                            <th className="px-2 py-2 font-medium sm:px-4">เดือน</th>
                            <th className="hidden px-4 py-2 text-right font-medium sm:table-cell">รายรับจากใบเสร็จ</th>
                            <th className="hidden px-4 py-2 text-right font-medium sm:table-cell">รายรับอื่น</th>
                            <th className="px-1.5 py-2 text-right font-medium sm:hidden">รายรับ</th>
                            <th className="px-1.5 py-2 text-right font-medium sm:px-4">รายจ่าย</th>
                            <th className="px-1.5 py-2 text-right font-medium sm:px-4">คงเหลือ</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {months.map((row) => {
                            const key = row.month.slice(0, 7);

                            return (
                                <tr key={key}>
                                    <td className="px-1.5 py-2 sm:px-4">
                                        <Link href={`/entries?month=${key}`} className="text-accent hover:underline">
                                            <span className="sm:hidden">
                                                {shortMonthNames[Number(key.slice(5)) - 1]}
                                            </span>
                                            <span className="hidden sm:inline">
                                                {monthNames[Number(key.slice(5)) - 1]}
                                            </span>
                                        </Link>
                                    </td>
                                    <td className={`hidden sm:table-cell ${money}`}>{formatMoney(row.receipts)}</td>
                                    <td className={`hidden sm:table-cell ${money}`}>{formatMoney(row.other_income)}</td>
                                    <td className={`sm:hidden ${money}`}>{formatMoney(income(row))}</td>
                                    <td className={money}>{formatMoney(row.expenses)}</td>
                                    <td className={money}>
                                        <Net amount={row.net} />
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                    <tfoot className="border-t-2 border-slate-200 bg-slate-50 font-bold text-slate-900">
                        <tr>
                            <th className="px-1.5 py-2 sm:px-4">รวมทั้งปี</th>
                            <td className={`hidden sm:table-cell ${money}`}>{formatMoney(totals.receipts)}</td>
                            <td className={`hidden sm:table-cell ${money}`}>{formatMoney(totals.other_income)}</td>
                            <td className={`sm:hidden ${money}`}>{formatMoney(income(totals))}</td>
                            <td className={money}>{formatMoney(totals.expenses)}</td>
                            <td className={money}>
                                <Net amount={totals.net} />
                            </td>
                        </tr>
                    </tfoot>
                </table>
            </div>
            <p className="mt-3 text-sm text-slate-600">ตัวเลขเป็นยอดก่อน VAT · ใบเสร็จที่ยกเลิกไม่นับ</p>
        </AppLayout>
    );
}
