import { Head, Link } from '@inertiajs/react';
import Wordmark from '../components/Wordmark';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <main className="flex min-h-dvh flex-col items-center justify-center gap-6 px-6 text-center">
            <Head title={String(error.status)} />
            <Wordmark className="text-5xl" />
            <p className="text-base text-mauve">
                <span className="font-semibold text-blush">{error.status}</span> · {error.message}
            </p>
            <Link href="/" className="min-h-11 rounded-full border border-plum-700 px-6 py-3 text-sm text-mauve">
                Back to your library
            </Link>
        </main>
    );
}
