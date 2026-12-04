import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import { typeLabels } from '../../lib/documents';
import type { DocumentType } from '../../types';
import Form, { type CustomerOption, type FormBusiness } from './Form';

interface Props {
    type: DocumentType;
    customers: CustomerOption[];
    business: FormBusiness;
    today: string;
}

export default function Create({ type, customers, business, today }: Props) {
    return (
        <AppLayout>
            <PageHeader title={`สร้าง${typeLabels[type]}`} />
            <Form
                action="/documents"
                method="post"
                type={type}
                customers={customers}
                business={business}
                today={today}
            />
        </AppLayout>
    );
}
