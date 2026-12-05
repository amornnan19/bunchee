import { statusLabel } from '../lib/documents';
import type { DocumentStatus, DocumentType } from '../types';

const tints: Record<DocumentStatus, string> = {
    open: 'bg-teal-100 text-teal-800',
    closed: 'bg-slate-200 text-slate-700',
    void: 'bg-red-100 text-red-800',
};

export default function StatusPill({ type, status }: { type: DocumentType; status: DocumentStatus }) {
    return (
        <span className={`inline-block rounded-full px-3 py-1 text-xs font-medium whitespace-nowrap ${tints[status]}`}>
            {statusLabel(type, status)}
        </span>
    );
}
