import { usePage } from '@inertiajs/react';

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
            <PageHeader title={`สวัสดี ${auth.user?.name ?? ''}`} />
            <dl className="grid gap-4 sm:grid-cols-3">
                <Stat label="ใบเสนอราคารออนุมัติ" value={String(open_quotations)} />
                <Stat label="ใบแจ้งหนี้รอชำระ" value={String(open_invoices)} />
                <Stat label="ยอดใบแจ้งหนี้รอชำระ" value={formatMoney(open_invoice_total)} />
            </dl>
        </AppLayout>
    );
}

function Stat({ label, value }: { label: string; value: string }) {
    return (
        <div className="rounded-md border border-slate-200 bg-white px-4 py-3">
            <dt className="text-sm text-slate-600">{label}</dt>
            <dd className="text-2xl font-bold tabular-nums text-slate-900">{value}</dd>
        </div>
    );
}
