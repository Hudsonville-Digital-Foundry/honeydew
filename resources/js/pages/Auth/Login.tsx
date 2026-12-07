import { Link } from '@inertiajs/react';
import { Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';

export default function Login() {
    const form = useRecord({ email: '', password: '' });

    return (
        <Front title="Sign in">
            <form
                className="space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', '/login');
                }}
            >
                <Text form={form} name="email" label="Email" type="email" autoComplete="username" />
                <Text form={form} name="password" label="Password" type="password" autoComplete="current-password" />
                <Button type="submit" className="w-full" disabled={form.saving}>
                    Sign in
                </Button>
                <Link href="/forgot-password" className="flex min-h-11 items-center font-semibold text-leaf underline">
                    Forgot your password?
                </Link>
            </form>
        </Front>
    );
}
