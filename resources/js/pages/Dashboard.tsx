import { Link, usePage } from '@inertiajs/react';

import { buttonClass } from '../components/Button';
import PageHeader from '../components/PageHeader';
import AppLayout from '../layouts/AppLayout';
import { formatMoney } from '../lib/documents';

interface Props {
    open_quotations: number;
    open_invoices: number;
    open_invoice_total: string;
}

export default function Dashboard({ open_quotations, open_invoices, open_invoice_total }: Props) {
    const { auth } = usePage().props;

    return (
        <AppLayout>
            <PageHeader title={`สวัสดี ${auth.user?.name ?? ''}`}>
                <Link href="/documents/create" className={buttonClass()}>
                    สร้างเอกสาร
                </Link>
            </PageHeader>
            <dl className="grid gap-4 sm:grid-cols-3">
                <Stat
                    label="ใบเสนอราคารออนุมัติ"
                    value={String(open_quotations)}
                    href="/documents?type=quotation&status=open"
                />
                <Stat label="ใบแจ้งหนี้รอชำระ" value={String(open_invoices)} href="/documents?type=invoice&status=open" />
                <Stat
                    label="ยอดใบแจ้งหนี้รอชำระ"
                    value={formatMoney(open_invoice_total)}
                    href="/documents?type=invoice&status=open"
                />
            </dl>
        </AppLayout>
    );
}

function Stat({ label, value, href }: { label: string; value: string; href: string }) {
    return (
        <div className="relative rounded-md border border-slate-200 bg-white px-4 py-3 hover:border-accent">
            <dt className="text-sm text-slate-600">{label}</dt>
            <dd className="text-2xl font-bold tabular-nums text-slate-900">
                <Link href={href} className="after:absolute after:inset-0">
                    {value}
                </Link>
            </dd>
        </div>
    );
}
