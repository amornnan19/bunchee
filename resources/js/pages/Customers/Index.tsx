import { Form, Link } from '@inertiajs/react';

import Button, { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import type { Customer, Paginated } from '../../types';

interface Props {
    customers: Paginated<Customer>;
    filters: { q: string };
}

export default function Index({ customers, filters }: Props) {
    return (
        <AppLayout>
            <PageHeader title="ลูกค้า">
                <Link href="/customers/create" className={buttonClass()}>
                    เพิ่มลูกค้า
                </Link>
            </PageHeader>
            <Form action="/customers" method="get" className="mb-4 flex max-w-md gap-2">
                <input
                    type="search"
                    name="q"
                    aria-label="ค้นหาชื่อลูกค้า"
                    placeholder="ค้นหาชื่อลูกค้า"
                    defaultValue={filters.q}
                    className="min-h-10 w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent"
                />
                <Button type="submit" variant="secondary">
                    ค้นหา
                </Button>
            </Form>
            {customers.data.length === 0 ? (
                <p className="rounded-md border border-slate-200 bg-white px-4 py-8 text-center text-slate-600">
                    ยังไม่มีลูกค้า
                </p>
            ) : (
                <div className="overflow-x-auto rounded-md border border-slate-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                            <tr>
                                <th className="px-4 py-2 font-medium">ชื่อ</th>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">เลขผู้เสียภาษี</th>
                                <th className="hidden px-4 py-2 font-medium sm:table-cell">ติดต่อ</th>
                                <th className="px-4 py-2" />
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {customers.data.map((customer) => (
                                <tr key={customer.id}>
                                    <td className="min-w-40 px-4 py-2 text-slate-900">{customer.name}</td>
                                    <td className="hidden px-4 py-2 text-slate-600 sm:table-cell">{customer.tax_id}</td>
                                    <td className="hidden px-4 py-2 text-slate-600 sm:table-cell">
                                        {[customer.contact_name, customer.phone].filter(Boolean).join(' · ')}
                                    </td>
                                    <td className="px-4 py-2">
                                        <div className="flex justify-end gap-2">
                                            <Link
                                                href={`/customers/${customer.id}/edit`}
                                                className={buttonClass('secondary', 'min-h-8 px-3 py-1')}
                                            >
                                                แก้ไข
                                            </Link>
                                            <Link
                                                href={`/customers/${customer.id}`}
                                                method="delete"
                                                as="button"
                                                onBefore={() => confirm('ลบลูกค้ารายนี้?')}
                                                className={buttonClass('dangerOutline', 'min-h-8 px-3 py-1')}
                                            >
                                                ลบ
                                            </Link>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination links={customers.links} />
        </AppLayout>
    );
}
