import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import type { Category, LedgerEntry } from '../../types';
import Form from './Form';

interface Props {
    entry: LedgerEntry;
    categories: Category[];
}

export default function Edit({ entry, categories }: Props) {
    return (
        <AppLayout>
            <PageHeader title="แก้ไขรายการ" />
            <Form
                action={`/entries/${entry.id}`}
                method="put"
                kind={entry.kind}
                categories={categories}
                entry={entry}
            />
        </AppLayout>
    );
}
