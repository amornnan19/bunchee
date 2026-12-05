import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import Form from './Form';

export default function Create() {
    return (
        <AppLayout>
            <PageHeader title="เพิ่มลูกค้า" />
            <Form action="/customers" method="post" />
        </AppLayout>
    );
}
