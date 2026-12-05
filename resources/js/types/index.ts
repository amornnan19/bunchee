export interface User {
    id: number;
    name: string;
    email: string;
}

export interface Business {
    name: string;
    address: string;
    tax_id: string | null;
    branch_code: string;
    phone: string | null;
    email: string | null;
    vat_registered: boolean;
}

export interface Customer {
    id: number;
    name: string;
    address: string | null;
    tax_id: string | null;
    branch_code: string | null;
    contact_name: string | null;
    email: string | null;
    phone: string | null;
}

export type EntryKind = 'expense' | 'income';

export interface Category {
    id: number;
    kind: EntryKind;
    name: string;
    entries_count?: number;
}

export interface LedgerEntry {
    id: number;
    category_id: number;
    kind: EntryKind;
    entry_date: string;
    description: string;
    counterparty: string | null;
    counterparty_tax_id: string | null;
    amount: string;
    vat_amount: string;
    withholding_amount: string;
    total: string;
    attachment_name: string | null;
    has_attachment: boolean;
    category?: Category;
}

export interface MonthSummary {
    month: string;
    receipts: string;
    other_income: string;
    expenses: string;
    net: string;
}

export type DocumentType = 'quotation' | 'invoice' | 'receipt';
export type DocumentStatus = 'open' | 'closed' | 'void';

export interface Party {
    name: string;
    address: string;
    tax_id: string;
    branch_code: string;
    phone: string;
    email: string;
}

export interface DocumentItem {
    id: number;
    position: number;
    description: string;
    quantity: string;
    unit: string | null;
    unit_price: string;
    amount: string;
}

export interface SalesDocument {
    id: number;
    customer_id: number;
    source_document_id: number | null;
    type: DocumentType;
    status: DocumentStatus;
    number: string;
    issue_date: string;
    due_date: string | null;
    language: 'th' | 'en';
    vat_registered: boolean;
    vat_rate: string;
    subtotal: string;
    vat_amount: string;
    total: string;
    seller: Party;
    buyer: Party;
    notes: string | null;
    items?: DocumentItem[];
}

export interface PaginationLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    links: PaginationLink[];
    total: number;
}

export interface SharedProps {
    name: string;
    status: string | null;
    error: string | null;
    auth: { user: User | null };
    [key: string]: unknown;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: SharedProps;
    }
}
