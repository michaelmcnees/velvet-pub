import type { InputHTMLAttributes } from 'react';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    name: string;
    error?: string;
}

export default function Field({ label, name, error, ...input }: Props) {
    const errorId = `${name}-error`;

    return (
        <div className="flex flex-col gap-2">
            <label htmlFor={name} className="text-sm font-medium text-mauve">
                {label}
            </label>
            <input
                id={name}
                name={name}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? errorId : undefined}
                className="h-12 rounded-2xl border border-plum-700 bg-plum-950 px-4 shadow-[inset_0_2px_6px_rgb(0_0_0_/0.45)] text-base text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none aria-invalid:border-danger"
                {...input}
            />
            {error && (
                <p id={errorId} className="text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}
