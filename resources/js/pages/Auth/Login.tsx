import { Form, Link } from '@inertiajs/react';

import Button from '../../components/Button';
import Field from '../../components/Field';
import GuestLayout from '../../layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout>
            <h1 className="mb-6 text-2xl font-bold">เข้าสู่ระบบ</h1>
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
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
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm text-slate-700">
                            <input type="checkbox" name="remember" value="1" className="size-4 accent-accent" />
                            จดจำการเข้าสู่ระบบ
                        </label>
                        <Button type="submit" disabled={processing}>
                            เข้าสู่ระบบ
                        </Button>
                    </>
                )}
            </Form>
            <p className="mt-6 text-sm text-slate-600">
                <Link href="/register" className="text-accent hover:underline">
                    ยังไม่มีบัญชี? สมัครใช้งาน
                </Link>
            </p>
        </GuestLayout>
    );
}
