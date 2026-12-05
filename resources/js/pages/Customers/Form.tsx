import { Form as InertiaForm, Link } from '@inertiajs/react';

import Button, { buttonClass } from '../../components/Button';
import Field from '../../components/Field';
import TextareaField from '../../components/TextareaField';
import type { Customer } from '../../types';

interface Props {
    action: string;
    method: 'post' | 'put';
    customer?: Customer;
}

export default function Form({ action, method, customer }: Props) {
    return (
        <InertiaForm action={action} method={method} className="flex max-w-xl flex-col gap-4">
            {({ errors, processing }) => (
                <>
                    <Field
                        name="name"
                        label="ชื่อลูกค้า"
                        defaultValue={customer?.name ?? ''}
                        required
                        error={errors.name}
                    />
                    <TextareaField
                        name="address"
                        label="ที่อยู่"
                        defaultValue={customer?.address ?? ''}
                        error={errors.address}
                    />
                    <Field
                        name="tax_id"
                        label="เลขประจำตัวผู้เสียภาษี"
                        defaultValue={customer?.tax_id ?? ''}
                        inputMode="numeric"
                        maxLength={13}
                        error={errors.tax_id}
                    />
                    <Field
                        name="branch_code"
                        label="รหัสสาขา"
                        defaultValue={customer?.branch_code ?? ''}
                        inputMode="numeric"
                        maxLength={5}
                        error={errors.branch_code}
                    />
                    <Field
                        name="contact_name"
                        label="ผู้ติดต่อ"
                        defaultValue={customer?.contact_name ?? ''}
                        error={errors.contact_name}
                    />
                    <Field
                        name="email"
                        label="อีเมล"
                        type="email"
                        defaultValue={customer?.email ?? ''}
                        error={errors.email}
                    />
                    <Field name="phone" label="โทรศัพท์" defaultValue={customer?.phone ?? ''} error={errors.phone} />
                    <div className="flex items-center gap-2">
                        <Button type="submit" disabled={processing}>
                            บันทึก
                        </Button>
                        <Link href="/customers" className={buttonClass('secondary')}>
                            ยกเลิก
                        </Link>
                    </div>
                </>
            )}
        </InertiaForm>
    );
}
