import type { ButtonHTMLAttributes } from 'react';

type Props = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary' | 'secondary' | 'danger' };

const styles = {
    primary: 'border-button bg-button text-white hover:bg-button-hover',
    secondary: 'border-hair bg-surface text-ink hover:bg-sunk',
    danger: 'border-hair bg-surface text-neg hover:bg-down-plane',
};

export default function Button({ variant = 'primary', type = 'button', ...button }: Props) {
    return (
        <button
            {...button}
            type={type}
            className={`min-h-9 rounded-lg border px-4 font-bold whitespace-nowrap disabled:opacity-50 ${styles[variant]}`}
        />
    );
}
