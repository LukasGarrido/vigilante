import type { InputHTMLAttributes } from 'react';

type Props = InputHTMLAttributes<HTMLInputElement> & { label: string; errors?: string[] };

export default function Field({ label, errors, ...input }: Props) {
    return (
        <label className="flex flex-col gap-1 text-sm text-slate-300">
            {label}
            <input
                {...input}
                aria-invalid={Boolean(errors)}
                className="rounded border border-slate-700 bg-slate-900 px-3 py-2 text-slate-100 aria-invalid:border-red-500"
            />
            {errors?.map((error) => (
                <span key={error} className="text-red-400">
                    {error}
                </span>
            ))}
        </label>
    );
}
