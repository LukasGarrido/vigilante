import type { InputHTMLAttributes } from 'react';

type Props = InputHTMLAttributes<HTMLInputElement> & { label: string; errors?: string[] };

export default function Field({ label, errors, ...input }: Props) {
    return (
        <label className="flex flex-col gap-1 text-xs font-semibold text-ink-2">
            {label}
            <input
                {...input}
                aria-invalid={Boolean(errors)}
                className="min-h-9 rounded-lg border border-field bg-surface px-2 text-sm font-normal text-ink hover:border-ink-2 focus-visible:-outline-offset-1 aria-invalid:border-down"
            />
            {errors?.map((error) => (
                <span key={error} className="text-neg">
                    {error}
                </span>
            ))}
        </label>
    );
}
