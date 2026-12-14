import { Form, Head, Link } from '@inertiajs/react';
import Button from '../../components/Button';
import AppLayout from '../../layouts/AppLayout';

// Unlock asks for the diary PIN before showing any entry.
export default function DiaryUnlock({ next }: { next: string }) {
    return (
        <AppLayout back="/together" title="Diary">
            <Head title="Diary locked" />
            <Form action="/together/diary/unlock" method="post" resetOnError className="flex max-w-xs flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <p className="text-base leading-relaxed text-mauve">
                            Your diary is locked. Enter your PIN to open it.
                        </p>
                        <input type="hidden" name="next" value={next} />
                        <label className="flex flex-col gap-2">
                            <span className="sr-only">Diary PIN</span>
                            <input
                                name="pin"
                                type="password"
                                inputMode="numeric"
                                pattern="[0-9]*"
                                autoComplete="off"
                                maxLength={8}
                                autoFocus
                                required
                                aria-invalid={errors.pin ? true : undefined}
                                className="h-16 rounded-2xl border border-plum-700 bg-plum-950 text-center font-serif text-4xl tracking-[0.5em] text-blush focus:border-rose focus:outline-none aria-invalid:border-danger"
                            />
                            {errors.pin && <span className="text-sm text-danger">{errors.pin}</span>}
                        </label>
                        <Button type="submit" disabled={processing}>
                            Unlock
                        </Button>
                        <Link href="/together/diary/pin" className="text-center text-sm text-mauve-dim hover:text-rose">
                            Forgot your PIN?
                        </Link>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
