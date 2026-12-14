import type { ButtonHTMLAttributes } from 'react';

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: 'primary' | 'quiet';
}

const variants = {
    primary: 'satin-rose text-night hover:brightness-105',
    quiet: 'border border-plum-700 text-mauve hover:border-rose hover:text-blush',
};

export default function Button({ variant = 'primary', className = '', ...button }: Props) {
    return (
        <button
            className={`inline-flex min-h-12 items-center justify-center gap-2 rounded-full px-6 text-base font-semibold transition-colors disabled:opacity-60 ${variants[variant]} ${className}`}
            {...button}
        />
    );
}
