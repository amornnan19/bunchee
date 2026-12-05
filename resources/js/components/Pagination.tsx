import { Link } from '@inertiajs/react';

import type { PaginationLink } from '../types';

const labels: Record<string, string> = { Previous: 'ก่อนหน้า', Next: 'ถัดไป' };

function label(link: PaginationLink) {
    const text = link.label.replace(/&\w+;/g, '').trim();

    return labels[text] ?? text;
}

export default function Pagination({ links }: { links: PaginationLink[] }) {
    if (links.length <= 3) {
        return null;
    }

    return (
        <nav aria-label="หน้า" className="mt-6 flex flex-wrap items-center gap-1">
            {links.map((link, index) =>
                link.url ? (
                    <Link
                        key={index}
                        href={link.url}
                        aria-current={link.active ? 'page' : undefined}
                        className="rounded-md border border-slate-300 bg-white px-3 py-1 text-sm text-slate-700 hover:bg-slate-50 aria-[current=page]:border-accent aria-[current=page]:font-medium aria-[current=page]:text-accent"
                    >
                        {label(link)}
                    </Link>
                ) : (
                    <span key={index} className="px-2 py-1 text-sm text-slate-400">
                        {label(link)}
                    </span>
                ),
            )}
        </nav>
    );
}
