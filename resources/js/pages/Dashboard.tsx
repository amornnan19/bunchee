import { usePage } from '@inertiajs/react';

import PageHeader from '../components/PageHeader';
import AppLayout from '../layouts/AppLayout';

export default function Dashboard() {
    const { auth } = usePage().props;

    return (
        <AppLayout>
            <PageHeader title={`สวัสดี ${auth.user?.name ?? ''}`} />
        </AppLayout>
    );
}
