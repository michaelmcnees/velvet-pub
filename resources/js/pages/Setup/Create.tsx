import { Form, Head } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AuthLayout from '../../layouts/AuthLayout';

export default function CreateFirstAdmin() {
    return (
        <AuthLayout intro="Let's set up your library. This first account is the admin, and you can invite others after.">
            <Head title="Set up" />
            <Form action="/setup" method="post" className="flex flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <Field label="Your name" name="name" autoComplete="name" required error={errors.name} />
                        <Field
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            inputMode="email"
                            autoCapitalize="none"
                            required
                            error={errors.email}
                        />
                        <Field
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            minLength={8}
                            required
                            error={errors.password}
                        />
                        <Field
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                        />
                        <Button type="submit" disabled={processing}>
                            Create my library
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
