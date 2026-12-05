import type { TextareaHTMLAttributes } from 'react';

interface Props extends TextareaHTMLAttributes<HTMLTextAreaElement> {
    name: string;
    label: string;
    error?: string;
}

export default function TextareaField({ name, label, error, ...input }: Props) {
    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={name} className="text-sm font-medium text-slate-700">
                {label}
            </label>
            <textarea
                id={name}
                name={name}
                rows={3}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? `${name}-error` : undefined}
                className="min-h-20 w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent aria-invalid:border-danger"
                {...input}
            />
            {error && (
                <p id={`${name}-error`} className="text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}
