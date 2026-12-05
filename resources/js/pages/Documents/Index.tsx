import { Link } from '@inertiajs/react';

import { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import StatusPill from '../../components/StatusPill';
import AppLayout from '../../layouts/AppLayout';
import { formatDate, formatMoney, statusFilterLabel, typeLabels } from '../../lib/documents';
import type { DocumentStatus, DocumentType, Paginated, SalesDocument } from '../../types';

interface Props {
    documents: Paginated<SalesDocument>;
    filters: { type: string; status: string };
}

const tabs = [
    { type: '', label: 'ทั้งหมด' },
    { type: 'quotation', label: 'ใบเสนอราคา' },
    { type: 'invoice', label: 'ใบแจ้งหนี้' },
    { type: 'receipt', label: 'ใบเสร็จ' },
];

const statusFilters: Record<DocumentStatus, true> = { open: true, closed: true, void: true };

const creatable: DocumentType[] = ['quotation', 'invoice', 'receipt'];

export default function Index({ documents, filters }: Props) {
    return (
        <AppLayout>
            <PageHeader title="เอกสารขาย">
                <details className="relative">
                    <summary className={buttonClass()}>สร้างเอกสาร</summary>
                    <div className="absolute right-0 z-10 mt-1 flex min-w-40 flex-col rounded-md border border-slate-200 bg-white py-1 shadow-md">
                        {creatable.map((type) => (
                            <Link
                                key={type}
                                href={`/documents/create?type=${type}`}
                                className="px-4 py-2 text-sm text-slate-700 hover:bg-slate-50"
                            >
                                {typeLabels[type]}
                            </Link>
                        ))}
                    </div>
                </details>
            </PageHeader>
            <nav aria-label="ประเภทเอกสาร" className="mb-4 flex flex-wrap gap-2">
                {tabs.map((tab) => (
                    <Link
                        key={tab.type}
                        href={tab.type ? `/documents?type=${tab.type}` : '/documents'}
                        aria-current={filters.type === tab.type ? 'page' : undefined}
                        className="rounded-md border border-slate-300 bg-white px-3 py-1 text-sm text-slate-700 hover:bg-slate-50 aria-[current=page]:border-accent aria-[current=page]:font-medium aria-[current=page]:text-accent"
                    >
                        {tab.label}
                    </Link>
                ))}
            </nav>
            {filters.status in statusFilters && (
                <p className="mb-4">
                    <Link
                        href={filters.type ? `/documents?type=${filters.type}` : '/documents'}
                        aria-label="เอาตัวกรองสถานะออก"
                        className="inline-flex items-center gap-2 rounded-full bg-slate-200 px-3 py-1 text-sm whitespace-nowrap text-slate-800 hover:bg-slate-300"
                    >
                        สถานะ: {statusFilterLabel(filters.type, filters.status as DocumentStatus)}
                        <span aria-hidden="true">×</span>
                    </Link>
                </p>
            )}
            {documents.data.length === 0 ? (
                <p className="rounded-md border border-slate-200 bg-white px-4 py-8 text-center text-slate-600">
                    ยังไม่มีเอกสาร
                </p>
            ) : (
                <div className="overflow-x-auto rounded-md border border-slate-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                            <tr>
                                <th className="px-3 py-2 font-medium sm:px-4">เลขที่</th>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">วันที่</th>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">ลูกค้า</th>
                                <th className="px-3 py-2 text-right font-medium sm:px-4">ยอดรวม</th>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">สถานะ</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {documents.data.map((doc) => {
                                const voided = doc.status === 'void';

                                return (
                                    <tr key={doc.id} className={voided ? 'bg-slate-50 text-slate-500' : undefined}>
                                        <td className="px-3 py-2 sm:px-4">
                                            <Link
                                                href={`/documents/${doc.id}`}
                                                className={`font-medium whitespace-nowrap hover:underline ${voided ? 'text-slate-500 line-through' : 'text-accent'}`}
                                            >
                                                {doc.number}
                                            </Link>
                                            <span className="block max-w-36 truncate text-xs text-slate-600 sm:hidden">
                                                {doc.buyer.name}
                                            </span>
                                        </td>
                                        <td className="hidden px-4 py-2 sm:table-cell">{formatDate(doc.issue_date)}</td>
                                        <td className="hidden px-4 py-2 sm:table-cell">{doc.buyer.name}</td>
                                        <td className="px-3 py-2 text-right sm:px-4">
                                            <span
                                                className={`block whitespace-nowrap tabular-nums ${voided ? '' : 'text-slate-900'}`}
                                            >
                                                {formatMoney(doc.total)}
                                            </span>
                                            <span className="mt-1 inline-block sm:hidden">
                                                <StatusPill type={doc.type} status={doc.status} />
                                            </span>
                                        </td>
                                        <td className="hidden px-4 py-2 sm:table-cell">
                                            <StatusPill type={doc.type} status={doc.status} />
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination links={documents.links} />
        </AppLayout>
    );
}
