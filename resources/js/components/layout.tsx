import { Head, Link, router, usePage } from '@inertiajs/react';
import { BookUser, Files, History, House, ListTodo, Search, Settings } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import type { Shared } from '@/types';

const nav = [
    { href: '/', label: 'House', icon: House, also: ['/rooms', '/things', '/plans', '/guests', '/labels'] },
    { href: '/todo', label: 'To do', icon: ListTodo, also: ['/jobs'] },
    { href: '/timeline', label: 'Timeline', icon: History, also: [] },
    { href: '/papers', label: 'Papers', icon: Files, also: [] },
    { href: '/people', label: 'People', icon: BookUser, also: [] },
];

export default function Layout({ title, children }: { title: string; children: ReactNode }) {
    const { url, props } = usePage<Shared>();
    const path = url.split(/[?#]/)[0] ?? '/';
    const houses = props.choices.houses;

    return (
        <div className="pb-28 md:pb-16">
            <Head title={title} />
            <header className="print:hidden mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 px-4 py-2 md:py-4">
                {houses.length > 1 ? (
                    <select
                        aria-label="House"
                        className="min-h-11 max-w-56 truncate bg-paper text-lg font-bold"
                        value={props.house.id}
                        onChange={(event) => router.post(`/houses/${event.target.value}/current`)}
                    >
                        {houses.map((house) => (
                            <option key={house.id} value={house.id}>
                                {house.name}
                            </option>
                        ))}
                    </select>
                ) : (
                    <Link href="/" className="min-w-0 truncate py-2 text-lg font-bold">
                        {props.house.name}
                    </Link>
                )}
                <nav
                    aria-label="Main"
                    className="fixed inset-x-0 bottom-0 z-10 flex border-t border-line bg-paper px-1 pb-[env(safe-area-inset-bottom)] md:static md:gap-1 md:border-0 md:p-0"
                >
                    {nav.map(({ href, label, icon: Icon, also }) => {
                        const here =
                            path === href ||
                            also.some((prefix) => path.startsWith(prefix)) ||
                            (href !== '/' && path.startsWith(href));

                        return (
                            <Link
                                key={href}
                                href={href}
                                aria-current={here ? 'page' : undefined}
                                className={`flex min-h-14 flex-1 flex-col items-center justify-center text-sm md:min-h-11 md:flex-none md:rounded-md md:px-3 md:text-base ${here ? 'font-bold md:bg-melon' : 'text-quiet'}`}
                            >
                                <span
                                    className={`rounded-full px-4 py-0.5 md:hidden ${here ? 'bg-melon text-ink' : ''}`}
                                >
                                    <Icon size={22} aria-hidden />
                                </span>
                                {label}
                            </Link>
                        );
                    })}
                </nav>
                <div className="ml-auto flex">
                    <Link href="/search" aria-label="Search" className="grid size-11 place-items-center">
                        <Search size={22} />
                    </Link>
                    <Link href="/settings" aria-label="Settings" className="-mr-2 grid size-11 place-items-center">
                        <Settings size={22} />
                    </Link>
                </div>
            </header>
            <main className="mx-auto max-w-6xl px-4">{children}</main>
            <Toast />
        </div>
    );
}

function Toast() {
    const { flash } = usePage();
    const [shown, setShown] = useState({ text: '', undo: '' });

    useEffect(() => {
        if (typeof flash.toast !== 'string') return;
        setShown({ text: flash.toast, undo: typeof flash.undo === 'string' ? flash.undo : '' });
        const timer = setTimeout(() => setShown({ text: '', undo: '' }), flash.undo ? 8000 : 4000);

        return () => clearTimeout(timer);
    }, [flash]);

    return (
        <div role="status" className="fixed inset-x-4 bottom-24 z-20 flex justify-center md:bottom-8">
            {shown.text && (
                <p className="flex items-center gap-4 rounded-md bg-ink px-4 py-2.5 font-semibold text-paper">
                    {shown.text}
                    {shown.undo && (
                        <button
                            type="button"
                            className="-my-2.5 min-h-11 underline"
                            onClick={() => {
                                router.delete(shown.undo, { preserveScroll: true });
                                setShown({ text: '', undo: '' });
                            }}
                        >
                            Undo
                        </button>
                    )}
                </p>
            )}
        </div>
    );
}
