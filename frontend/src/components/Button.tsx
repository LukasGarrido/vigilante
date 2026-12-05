import type { ButtonHTMLAttributes } from 'react';

type Props = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary' | 'ghost' | 'danger' };

const styles = {
    primary: 'bg-sky-600 text-white hover:bg-sky-500',
    ghost: 'text-slate-300 hover:bg-slate-800',
    danger: 'bg-red-700 text-white hover:bg-red-600',
};

export default function Button({ variant = 'primary', type = 'button', ...button }: Props) {
    return <button {...button} type={type} className={`rounded px-3 py-2 text-sm font-medium disabled:opacity-50 ${styles[variant]}`} />;
}
