import { Form, Head, Link } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';

export default function Password() {
    return (
        <AppLayout title="Account">
            <Head title="Account" />
            <Form
                action="/account/password"
                method="put"
                resetOnSuccess
                resetOnError
                className="flex max-w-md flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <h2 className="font-serif text-2xl font-medium text-rose">Change password</h2>
                        <Field
                            label="Current password"
                            name="current_password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.current_password}
                        />
                        <Field
                            label="New password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            minLength={8}
                            required
                            error={errors.password}
                        />
                        <Field
                            label="Confirm new password"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                        />
                        <Button type="submit" disabled={processing}>
                            Update password
                        </Button>
                    </>
                )}
            </Form>
            <Link
                href="/manage"
                className="flex min-h-12 max-w-md items-center justify-center rounded-full border border-plum-700 text-base font-medium text-mauve hover:border-rose hover:text-rose lg:hidden"
            >
                Manage Velvet
            </Link>
            <Link
                href="/account/tokens"
                className="flex min-h-12 max-w-md items-center justify-center rounded-full border border-plum-700 text-base font-medium text-mauve hover:border-rose hover:text-rose"
            >
                Connect Claude
            </Link>
            <Form action="/logout" method="post">
                {({ processing }) => (
                    <Button type="submit" variant="quiet" disabled={processing} className="w-full max-w-md">
                        Sign out
                    </Button>
                )}
            </Form>
        </AppLayout>
    );
}
