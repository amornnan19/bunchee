import type { ReactNode } from 'react';

interface Props {
    title: string;
    /** Sits next to the title, e.g. a status pill. */
    badge?: ReactNode;
    children?: ReactNode;
}

export default function PageHeader({ title, badge, children }: Props) {
    return (
        <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
            <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
                <h1 className="min-w-0 text-2xl font-bold break-words text-slate-900">{title}</h1>
                {badge}
            </div>
            {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
        </div>
    );
}
