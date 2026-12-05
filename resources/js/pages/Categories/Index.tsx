import { Link, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import Button, { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import type { Category, EntryKind } from '../../types';

interface Props {
    expense: Category[];
    income: Category[];
}

const inputClass =
    'min-h-10 w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent aria-invalid:border-danger';

function Row({ category }: { category: Category }) {
    const [editing, setEditing] = useState(false);
    const { data, setData, put, processing, errors, clearErrors } = useForm({ name: category.name });

    function save(event: FormEvent) {
        event.preventDefault();
        put(`/categories/${category.id}`, { preserveScroll: true, onSuccess: () => setEditing(false) });
    }

    function cancel() {
        setData('name', category.name);
        clearErrors();
        setEditing(false);
    }

    if (editing) {
        return (
            <li className="px-4 py-3">
                <form onSubmit={save} className="flex flex-wrap items-start gap-2">
                    <div className="min-w-40 flex-1">
                        <input
                            name="name"
                            aria-label="ชื่อหมวดหมู่"
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            aria-invalid={errors.name ? true : undefined}
                            className={inputClass}
                            autoFocus
                        />
                        {errors.name && <p className="mt-1 text-sm text-danger">{errors.name}</p>}
                    </div>
                    <Button type="submit" disabled={processing}>
                        บันทึก
                    </Button>
                    <Button variant="secondary" onClick={cancel}>
                        ยกเลิก
                    </Button>
                </form>
            </li>
        );
    }

    return (
        <li className="flex flex-wrap items-center justify-between gap-2 px-4 py-3">
            <span className="min-w-0 wrap-anywhere text-slate-900">
                {category.name}
                {!!category.entries_count && (
                    <span className="ml-2 text-sm text-slate-600">{category.entries_count} รายการ</span>
                )}
            </span>
            <div className="flex gap-2">
                <Button variant="secondary" className="min-h-8 px-3 py-1" onClick={() => setEditing(true)}>
                    เปลี่ยนชื่อ
                </Button>
                <Link
                    href={`/categories/${category.id}`}
                    method="delete"
                    as="button"
                    preserveScroll
                    onBefore={() => confirm('ลบหมวดหมู่นี้?')}
                    className={buttonClass('dangerOutline', 'min-h-8 px-3 py-1')}
                >
                    ลบ
                </Link>
            </div>
        </li>
    );
}

function AddForm({ kind }: { kind: EntryKind }) {
    const { data, setData, post, processing, errors, reset } = useForm({ kind, name: '' });

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/categories', { preserveScroll: true, onSuccess: () => reset('name') });
    }

    return (
        <form onSubmit={submit} className="flex flex-wrap items-start gap-2 border-t border-slate-200 px-4 py-3">
            <div className="min-w-40 flex-1">
                <input
                    name="name"
                    aria-label="ชื่อหมวดหมู่"
                    placeholder="ชื่อหมวดหมู่"
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    aria-invalid={errors.name ? true : undefined}
                    className={inputClass}
                />
                {errors.name && <p className="mt-1 text-sm text-danger">{errors.name}</p>}
            </div>
            <Button type="submit" disabled={processing}>
                เพิ่ม
            </Button>
        </form>
    );
}

function Section({ title, kind, categories }: { title: string; kind: EntryKind; categories: Category[] }) {
    return (
        <section className="mb-8">
            <h2 className="mb-3 text-lg font-bold text-slate-900">{title}</h2>
            <div className="rounded-md border border-slate-200 bg-white">
                <ul className="divide-y divide-slate-100">
                    {categories.map((category) => (
                        <Row key={category.id} category={category} />
                    ))}
                </ul>
                <AddForm kind={kind} />
            </div>
        </section>
    );
}

export default function Index({ expense, income }: Props) {
    return (
        <AppLayout>
            <PageHeader title="หมวดหมู่">
                <Link href="/entries" className={buttonClass('secondary')}>
                    กลับไปรายรับ-รายจ่าย
                </Link>
            </PageHeader>
            <Section title="หมวดหมู่รายจ่าย" kind="expense" categories={expense} />
            <Section title="หมวดหมู่รายรับ" kind="income" categories={income} />
        </AppLayout>
    );
}
