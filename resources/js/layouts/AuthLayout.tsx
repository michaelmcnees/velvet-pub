import type { ReactNode } from 'react';
import Wordmark from '../components/Wordmark';

export default function AuthLayout({ intro, children }: { intro: string; children: ReactNode }) {
    return (
        <main className="flex min-h-dvh flex-col justify-center px-6 pt-[max(2rem,env(safe-area-inset-top))] pb-[max(2rem,env(safe-area-inset-bottom))]">
            <div className="mx-auto flex w-full max-w-sm flex-col gap-10">
                <header className="flex flex-col gap-2">
                    <h1>
                        <Wordmark className="text-6xl" />
                    </h1>
                    <p className="text-base text-mauve">{intro}</p>
                </header>
                {children}
            </div>
        </main>
    );
}
