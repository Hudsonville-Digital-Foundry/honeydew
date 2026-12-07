import { Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';

export default function Setup() {
    const form = useRecord({ code: '', name: '', email: '', password: '' });

    return (
        <Front title="Set up your Honeydew">
            <form
                className="space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', '/setup');
                }}
            >
                <Text
                    form={form}
                    name="code"
                    label="Setup code"
                    hint="It's in the server log, so only you can claim this install."
                />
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
                    Create your account
                </Button>
            </form>
        </Front>
    );
}
