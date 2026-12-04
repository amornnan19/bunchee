import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import { typeLabels } from '../../lib/documents';
import type { SalesDocument } from '../../types';
import Form, { type CustomerOption, type FormBusiness } from './Form';

interface Props {
    document: SalesDocument;
    customers: CustomerOption[];
    business: FormBusiness;
}

export default function Edit({ document, customers, business }: Props) {
    return (
        <AppLayout>
            <PageHeader title={`แก้ไข${typeLabels[document.type]} ${document.number}`} />
            <Form
                action={`/documents/${document.id}`}
                method="put"
                type={document.type}
                customers={customers}
                business={business}
                document={document}
            />
        </AppLayout>
    );
}
