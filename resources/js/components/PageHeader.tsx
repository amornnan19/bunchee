import type { ReactNode } from 'react';

interface Props {
    title: string;
    children?: ReactNode;
}

export default function PageHeader({ title, children }: Props) {
    return (
        <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
            <h1 className="text-2xl font-bold text-slate-900">{title}</h1>
            {children && <div className="flex items-center gap-2">{children}</div>}
        </div>
    );
}
