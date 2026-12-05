import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import type { Category, EntryKind } from '../../types';
import Form from './Form';

interface Props {
    kind: EntryKind;
    categories: Category[];
    today: string;
}

export default function Create({ kind, categories, today }: Props) {
    return (
        <AppLayout>
            <PageHeader title={kind === 'expense' ? 'บันทึกรายจ่าย' : 'บันทึกรายรับ'} />
            <Form action="/entries" method="post" kind={kind} categories={categories} today={today} />
        </AppLayout>
    );
}
