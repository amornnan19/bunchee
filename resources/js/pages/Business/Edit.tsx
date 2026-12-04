import { Form } from '@inertiajs/react';

import Button from '../../components/Button';
import Field from '../../components/Field';
import PageHeader from '../../components/PageHeader';
import TextareaField from '../../components/TextareaField';
import AppLayout from '../../layouts/AppLayout';
import type { Business } from '../../types';

export default function Edit({ business }: { business: Business }) {
    return (
        <AppLayout>
            <PageHeader title="ข้อมูลกิจการ" />
            <Form action="/business" method="put" className="flex max-w-xl flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field name="name" label="ชื่อกิจการ" defaultValue={business.name} required error={errors.name} />
                        <TextareaField
                            name="address"
                            label="ที่อยู่"
                            defaultValue={business.address}
                            required
                            error={errors.address}
                        />
                        <Field
                            name="tax_id"
                            label="เลขประจำตัวผู้เสียภาษี (13 หลัก)"
                            defaultValue={business.tax_id ?? ''}
                            inputMode="numeric"
                            maxLength={13}
                            error={errors.tax_id}
                        />
                        <Field
                            name="branch_code"
                            label="รหัสสาขา (00000 = สำนักงานใหญ่)"
                            defaultValue={business.branch_code}
                            inputMode="numeric"
                            maxLength={5}
                            required
                            error={errors.branch_code}
                        />
                        <Field name="phone" label="โทรศัพท์" defaultValue={business.phone ?? ''} error={errors.phone} />
                        <Field
                            name="email"
                            label="อีเมล"
                            type="email"
                            defaultValue={business.email ?? ''}
                            error={errors.email}
                        />
                        <label className="flex items-center gap-2 text-sm text-slate-700">
                            <input
                                type="checkbox"
                                name="vat_registered"
                                value="1"
                                defaultChecked={business.vat_registered}
                                className="size-4 accent-accent"
                            />
                            จดทะเบียนภาษีมูลค่าเพิ่ม (VAT 7%)
                        </label>
                        <div>
                            <Button type="submit" disabled={processing}>
                                บันทึก
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
