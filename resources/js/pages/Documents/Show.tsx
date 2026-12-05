import { Link } from '@inertiajs/react';

import { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import StatusPill from '../../components/StatusPill';
import AppLayout from '../../layouts/AppLayout';
import { branchLabel, documentTitle, formatDate, formatMoney, formatQuantity } from '../../lib/documents';
import type { DocumentItem, DocumentType, Party, SalesDocument } from '../../types';

interface Props {
    document: SalesDocument;
    source?: DocumentLink;
    issued?: DocumentLink;
}

interface DocumentLink {
    id: number;
    number: string;
    type: DocumentType;
}

const convertLabels: Partial<Record<DocumentType, string>> = {
    quotation: 'ออกใบแจ้งหนี้',
    invoice: 'ออกใบเสร็จ',
};

export default function Show({ document: doc, source, issued }: Props) {
    const open = doc.status === 'open';
    const editable = open && doc.type !== 'receipt';
    const convertLabel = convertLabels[doc.type];

    return (
        <AppLayout>
            <PageHeader
                title={`${documentTitle(doc.type, doc.vat_registered)} ${doc.number}`}
                badge={<StatusPill type={doc.type} status={doc.status} />}
            >
                <a href={`/documents/${doc.id}/pdf`} className={buttonClass('secondary')}>
                    ดาวน์โหลด PDF
                </a>
                {editable && (
                    <Link href={`/documents/${doc.id}/edit`} className={buttonClass('secondary')}>
                        แก้ไข
                    </Link>
                )}
                {editable && convertLabel && (
                    <Link href={`/documents/${doc.id}/conversion`} method="post" as="button" className={buttonClass()}>
                        {convertLabel}
                    </Link>
                )}
                {open && (
                    <Link
                        href={`/documents/${doc.id}/void`}
                        method="post"
                        as="button"
                        onBefore={() => confirm('ยกเลิกเอกสารนี้? ยกเลิกแล้วแก้กลับไม่ได้')}
                        className={buttonClass('dangerOutline')}
                    >
                        ยกเลิกเอกสาร
                    </Link>
                )}
            </PageHeader>

            <div className="flex flex-col gap-6 rounded-md border border-slate-200 bg-white p-6">
                <dl className="grid gap-x-8 gap-y-1 text-sm sm:grid-cols-2">
                    <div className="flex gap-2">
                        <dt className="text-slate-600">เลขที่</dt>
                        <dd className="font-medium text-slate-900">{doc.number}</dd>
                    </div>
                    <div className="flex gap-2">
                        <dt className="text-slate-600">วันที่</dt>
                        <dd className="text-slate-900">{formatDate(doc.issue_date)}</dd>
                    </div>
                    {doc.due_date && doc.type !== 'receipt' && (
                        <div className="flex gap-2">
                            <dt className="text-slate-600">{doc.type === 'quotation' ? 'ยืนราคาถึง' : 'ครบกำหนด'}</dt>
                            <dd className="text-slate-900">{formatDate(doc.due_date)}</dd>
                        </div>
                    )}
                    {source && (
                        <div className="flex gap-2">
                            <dt className="text-slate-600">อ้างอิง</dt>
                            <dd>
                                <Link href={`/documents/${source.id}`} className="text-accent hover:underline">
                                    {source.number}
                                </Link>
                            </dd>
                        </div>
                    )}
                    {issued && (
                        <div className="flex gap-2">
                            <dt className="text-slate-600">ออกเป็น</dt>
                            <dd>
                                <Link href={`/documents/${issued.id}`} className="text-accent hover:underline">
                                    {issued.number}
                                </Link>
                            </dd>
                        </div>
                    )}
                </dl>

                <div className="grid gap-6 sm:grid-cols-2">
                    <PartyBlock title="ผู้ขาย" party={doc.seller} />
                    <PartyBlock title="ลูกค้า" party={doc.buyer} />
                </div>

                <ItemsList items={doc.items ?? []} />

                <dl className="ml-auto grid w-full max-w-xs grid-cols-2 gap-x-4 gap-y-1 text-sm">
                    <dt className="text-slate-600">รวมเป็นเงิน</dt>
                    <dd className="text-right tabular-nums">{formatMoney(doc.subtotal)}</dd>
                    {doc.vat_registered && (
                        <>
                            <dt className="text-slate-600">ภาษีมูลค่าเพิ่ม 7%</dt>
                            <dd className="text-right tabular-nums">{formatMoney(doc.vat_amount)}</dd>
                        </>
                    )}
                    <dt className="font-bold text-slate-900">จำนวนเงินรวมทั้งสิ้น</dt>
                    <dd className="text-right font-bold tabular-nums text-slate-900">{formatMoney(doc.total)}</dd>
                </dl>

                {doc.notes && (
                    <div className="text-sm">
                        <h2 className="font-medium text-slate-700">หมายเหตุ</h2>
                        <p className="whitespace-pre-line text-slate-900">{doc.notes}</p>
                    </div>
                )}
            </div>
        </AppLayout>
    );
}

function ItemsList({ items }: { items: DocumentItem[] }) {
    return (
        <>
            <ul className="divide-y divide-slate-100 text-sm sm:hidden">
                {items.map((item) => (
                    <li key={item.id} className="flex flex-col gap-1 py-3 first:pt-0">
                        <p className="break-words whitespace-pre-line text-slate-900">
                            {item.position}. {item.description}
                        </p>
                        <div className="flex items-baseline justify-between gap-3">
                            <span className="min-w-0 text-slate-600">
                                {formatQuantity(item.quantity)}
                                {item.unit && ` ${item.unit}`} × {formatMoney(item.unit_price)}
                            </span>
                            <span className="font-medium whitespace-nowrap tabular-nums text-slate-900">
                                {formatMoney(item.amount)}
                            </span>
                        </div>
                    </li>
                ))}
            </ul>
            <div className="hidden overflow-x-auto sm:block">
                <table className="w-full min-w-[32rem] text-left text-sm">
                    <thead className="border-b border-slate-200 text-slate-600">
                        <tr>
                            <th className="py-2 pr-3 font-medium">ลำดับ</th>
                            <th className="px-3 py-2 font-medium">รายการ</th>
                            <th className="px-3 py-2 text-right font-medium">จำนวน</th>
                            <th className="px-3 py-2 font-medium">หน่วย</th>
                            <th className="px-3 py-2 text-right font-medium">ราคาต่อหน่วย</th>
                            <th className="py-2 pl-3 text-right font-medium">จำนวนเงิน</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {items.map((item) => (
                            <tr key={item.id}>
                                <td className="py-2 pr-3 text-slate-600">{item.position}</td>
                                <td className="px-3 py-2 whitespace-pre-line text-slate-900">{item.description}</td>
                                <td className="px-3 py-2 text-right tabular-nums">{formatQuantity(item.quantity)}</td>
                                <td className="px-3 py-2 text-slate-600">{item.unit}</td>
                                <td className="px-3 py-2 text-right tabular-nums">{formatMoney(item.unit_price)}</td>
                                <td className="py-2 pl-3 text-right tabular-nums">{formatMoney(item.amount)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

function PartyBlock({ title, party }: { title: string; party: Party }) {
    return (
        <div className="text-sm">
            <h2 className="mb-1 font-medium text-slate-700">{title}</h2>
            <p className="font-medium text-slate-900">{party.name}</p>
            {party.address && <p className="whitespace-pre-line text-slate-600">{party.address}</p>}
            {party.tax_id && (
                <p className="text-slate-600">
                    เลขประจำตัวผู้เสียภาษี {party.tax_id}
                    {party.branch_code && ` ${branchLabel(party.branch_code)}`}
                </p>
            )}
            {party.phone && <p className="text-slate-600">{party.phone}</p>}
            {party.email && <p className="text-slate-600">{party.email}</p>}
        </div>
    );
}
