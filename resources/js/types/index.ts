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
    auth: { user: User | null };
    [key: string]: unknown;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: SharedProps;
    }
}
