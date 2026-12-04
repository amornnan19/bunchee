import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import type { Customer } from '../../types';
import Form from './Form';

export default function Edit({ customer }: { customer: Customer }) {
    return (
        <AppLayout>
            <PageHeader title="แก้ไขลูกค้า" />
            <Form action={`/customers/${customer.id}`} method="put" customer={customer} />
        </AppLayout>
    );
}
