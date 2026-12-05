import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { buttonClass } from '../components/Button';

const nav = [
    { href: '/dashboard', label: 'แดชบอร์ด' },
    { href: '/documents', label: 'เอกสารขาย' },
    { href: '/entries', label: 'รายรับ-รายจ่าย' },
    { href: '/summary', label: 'สรุป' },
    { href: '/customers', label: 'ลูกค้า' },
    { href: '/business/edit', label: 'ข้อมูลกิจการ' },
];

export default function AppLayout({ children }: { children: ReactNode }) {
    const { name, status, error, auth } = usePage().props;
    const path = usePage().url.split('?')[0];
    const isCurrent = (href: string) =>
        path.startsWith(href) || (href === '/entries' && path.startsWith('/categories'));

    return (
        <div className="min-h-screen bg-slate-50">
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto max-w-5xl px-4 py-3">
                    <div className="flex flex-wrap items-center gap-x-6 gap-y-2 md:flex-nowrap">
                        <Link href="/dashboard" className="text-lg font-bold text-accent">
                            {name}
                        </Link>
                        <nav className="order-last flex w-full flex-wrap items-center gap-x-4 gap-y-2 md:order-none md:w-auto">
                            {nav.map((item) => (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    aria-current={isCurrent(item.href) ? 'page' : undefined}
                                    className="text-sm text-slate-600 hover:text-slate-900 aria-[current=page]:font-medium aria-[current=page]:text-accent"
                                >
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                        {auth.user && (
                            <div className="ml-auto flex items-center gap-3">
                                <span className="hidden max-w-[16ch] truncate text-sm text-slate-600 sm:inline">
                                    {auth.user.name}
                                </span>
                                <Link
                                    href="/logout"
                                    method="post"
                                    as="button"
                                    className={buttonClass('secondary', 'min-h-8 px-3 py-1')}
                                >
                                    ออกจากระบบ
                                </Link>
                            </div>
                        )}
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-5xl px-4 py-8">
                {status && (
                    <div
                        role="status"
                        className="mb-6 rounded-md border border-teal-200 bg-teal-50 px-4 py-3 text-sm text-teal-900"
                    >
                        {status}
                    </div>
                )}
                {error && (
                    <div
                        role="alert"
                        className="mb-6 rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-900"
                    >
                        {error}
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}
