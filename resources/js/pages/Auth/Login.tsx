import { Form, Head } from '@inertiajs/react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import Status from '../../components/Status';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout intro="Welcome back. Sign in to your library.">
            <Head title="Sign in" />
            <Status />
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-5">
                {({ errors, processing }) => (
                    <>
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
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        <label className="flex min-h-11 items-center gap-3 text-sm text-mauve">
                            <input type="checkbox" name="remember" value="1" className="size-5 accent-rose" />
                            Keep me signed in on this device
                        </label>
                        <Button type="submit" disabled={processing}>
                            Sign in
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
