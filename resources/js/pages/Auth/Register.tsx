import { Form, Link } from '@inertiajs/react';

import Button from '../../components/Button';
import Field from '../../components/Field';
import GuestLayout from '../../layouts/GuestLayout';

export default function Register() {
    return (
        <GuestLayout>
            <h1 className="mb-6 text-2xl font-bold">สมัครใช้งาน</h1>
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <Field name="name" label="ชื่อ" autoComplete="name" required error={errors.name} />
                        <Field
                            name="email"
                            label="อีเมล"
                            type="email"
                            autoComplete="email"
                            required
                            error={errors.email}
                        />
                        <Field
                            name="password"
                            label="รหัสผ่าน"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password}
                        />
                        <Field
                            name="password_confirmation"
                            label="ยืนยันรหัสผ่าน"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password_confirmation}
                        />
                        <Button type="submit" disabled={processing}>
                            สมัครใช้งาน
                        </Button>
                    </>
                )}
            </Form>
            <p className="mt-6 text-sm text-slate-600">
                <Link href="/login" className="text-accent hover:underline">
                    มีบัญชีแล้ว? เข้าสู่ระบบ
                </Link>
            </p>
        </GuestLayout>
    );
}
