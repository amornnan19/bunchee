import { Link, usePage } from '@inertiajs/react';

import { buttonClass } from '../components/Button';

export default function Welcome() {
    const { name } = usePage().props;

    return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-6 bg-slate-50 px-4">
            <h1 className="text-3xl font-bold text-accent">{name}</h1>
            <div className="flex items-center gap-3">
                <Link href="/login" className={buttonClass('primary')}>
                    เข้าสู่ระบบ
                </Link>
                <Link href="/register" className={buttonClass('secondary')}>
                    สมัครใช้งาน
                </Link>
            </div>
        </div>
    );
}
