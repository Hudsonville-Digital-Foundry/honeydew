import type { Job, Upkeep } from '@/types';

// Dates travel as 2026-12-06. Reading one at noon keeps it on the same day in every time zone.
const read = (date: string) => new Date(`${date}T12:00:00`);

export function day(date: string) {
    return read(date).toLocaleDateString('en-US', { month: 'long', day: 'numeric', year: 'numeric' });
}

export function daysUntil(date: string, today: string) {
    return Math.round((read(date).getTime() - read(today).getTime()) / 86_400_000);
}

export function due(date: string, today: string) {
    const days = daysUntil(date, today);
    if (days === 0) return 'Today';
    if (days === 1) return 'Tomorrow';
    if (days === -1) return '1 day late';
    if (days < 0) return `${-days} days late`;
    if (days < 14) return `In ${days} days`;

    const sameYear = date.slice(0, 4) === today.slice(0, 4);

    return read(date).toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric',
        year: sameYear ? undefined : 'numeric',
    });
}

export function money(cents: number) {
    return (cents / 100).toLocaleString('en-US', {
        style: 'currency',
        currency: 'USD',
        minimumFractionDigits: cents % 100 === 0 ? 0 : 2,
    });
}

export const months = Array.from({ length: 12 }, (_, month) =>
    new Date(2026, month, 1).toLocaleDateString('en-US', { month: 'long' }),
);

export function rhythm({ every, unit, month, from_month, to_month }: Upkeep) {
    if (month) return every === 1 ? `Every ${months[month - 1]}` : `Every ${every} years in ${months[month - 1]}`;
    const season = from_month && to_month ? `, ${months[from_month - 1]} to ${months[to_month - 1]}` : '';

    return (every === 1 ? `Every ${unit.slice(0, -1)}` : `Every ${every} ${unit}`) + season;
}

export function where(item: Upkeep | Job) {
    return item.thing?.name ?? item.place?.name ?? 'Whole house';
}

export function list(names: string[]) {
    return new Intl.ListFormat('en-US').format(names);
}

export const floors: Record<string, string> = {
    attic: 'Attic',
    third: 'Third floor',
    second: 'Second floor',
    main: 'Main floor',
    basement: 'Basement',
    outside: 'Outside',
};

export const stages = { todo: 'To do', waiting: 'Waiting', doing: 'Doing now' };

export const paperKinds: Record<string, string> = {
    manual: 'Manual',
    warranty: 'Warranty',
    receipt: 'Receipt',
    photo: 'Photo',
    permit: 'Permit',
    inspection: 'Inspection',
    other: 'Something else',
};
