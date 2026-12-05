import type { ButtonHTMLAttributes } from 'react';

type Variant = 'primary' | 'secondary' | 'dangerOutline';

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant;
}

const variants: Record<Variant, string> = {
    primary: 'bg-accent text-white hover:bg-accent-hover focus-visible:outline-accent',
    secondary: 'border border-slate-300 bg-white text-slate-700 hover:bg-slate-50 focus-visible:outline-slate-500',
    dangerOutline: 'border border-danger bg-white text-danger hover:bg-red-50 focus-visible:outline-danger',
};

export function buttonClass(variant: Variant = 'primary', className = '') {
    return `inline-flex min-h-10 whitespace-nowrap cursor-pointer items-center justify-center rounded-md px-4 py-2 text-sm font-medium focus-visible:outline-2 focus-visible:outline-offset-2 disabled:cursor-not-allowed disabled:opacity-60 ${variants[variant]} ${className}`;
}

export default function Button({ variant = 'primary', className = '', type = 'button', ...props }: Props) {
    return <button type={type} className={buttonClass(variant, className)} {...props} />;
}
