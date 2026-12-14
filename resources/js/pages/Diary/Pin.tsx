import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';

const pinInput = {
    type: 'password',
    inputMode: 'numeric',
    pattern: '[0-9]{4,8}',
    maxLength: 8,
    autoComplete: 'off',
} as const;

// Pin sets, changes or removes the PIN that locks the diary on this account.
export default function DiaryPin({ hasPin }: { hasPin: boolean }) {
    const [usePassword, setUsePassword] = useState(false);

    return (
        <AppLayout back="/together/diary" title="Diary lock">
            <Head title="Diary lock" />
            <p className="max-w-md text-base leading-relaxed text-mauve">
                A PIN keeps the diary, and diary previews around Velvet, hidden even while you stay signed in. It locks
                again after 10 minutes away, or when you tap Lock.
            </p>

            <Form
                action="/together/diary/pin"
                method="put"
                resetOnSuccess
                resetOnError
                className="flex max-w-md flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <h2 className="font-serif text-2xl text-rose">{hasPin ? 'Change your PIN' : 'Set a PIN'}</h2>
                        {hasPin && (
                            <Field
                                label="Current PIN"
                                name="current_pin"
                                {...pinInput}
                                required
                                error={errors.current_pin}
                            />
                        )}
                        <Field label="New PIN (4 to 8 digits)" name="pin" {...pinInput} required error={errors.pin} />
                        <Field label="New PIN again" name="pin_confirmation" {...pinInput} required />
                        <Button type="submit" disabled={processing}>
                            {hasPin ? 'Change PIN' : 'Lock my diary'}
                        </Button>
                    </>
                )}
            </Form>

            {hasPin && (
                <Form
                    action="/together/diary/pin"
                    method="delete"
                    resetOnError
                    className="flex max-w-md flex-col gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <h2 className="font-serif text-2xl text-rose">Turn the lock off</h2>
                            {usePassword ? (
                                <Field
                                    label="Your account password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    error={errors.password}
                                />
                            ) : (
                                <Field
                                    label="Current PIN"
                                    name="current_pin"
                                    {...pinInput}
                                    required
                                    error={errors.current_pin}
                                />
                            )}
                            <button
                                type="button"
                                onClick={() => setUsePassword(!usePassword)}
                                className="self-start text-sm text-mauve-dim hover:text-rose"
                            >
                                {usePassword ? 'Use my PIN instead' : 'Forgot your PIN? Use your account password'}
                            </button>
                            <button
                                type="submit"
                                disabled={processing}
                                className="min-h-12 rounded-full border border-plum-700 text-base font-medium text-mauve hover:border-danger hover:text-danger"
                            >
                                Remove the PIN
                            </button>
                        </>
                    )}
                </Form>
            )}
        </AppLayout>
    );
}
