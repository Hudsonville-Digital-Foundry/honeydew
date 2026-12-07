import { Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';

export default function Join({ name, token }: { name: string; token: string }) {
    const form = useRecord({ name, email: '', password: '' });

    return (
        <Front title="Join the household">
            <form
                className="space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', `/join/${token}`);
                }}
            >
                <Text form={form} name="name" label="Your name" autoComplete="name" />
                <Text form={form} name="email" label="Email" type="email" autoComplete="username" />
                <Text
                    form={form}
                    name="password"
                    label="Password"
                    type="password"
                    autoComplete="new-password"
                    hint="At least 10 characters."
                />
                <Button type="submit" className="w-full" disabled={form.saving}>
                    Join
                </Button>
            </form>
        </Front>
    );
}
