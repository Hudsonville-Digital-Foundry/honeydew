import type { FormDataConvertible } from '@inertiajs/core';
import { router, usePage } from '@inertiajs/react';
import { X } from 'lucide-react';
import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import type { Choice, Fact, Shared } from '@/types';

type Value = string | number | boolean | null | Fact[] | string[] | number[];
type Values = Record<string, Value>;

/** A form for one record. Text boxes hold text; blanks go to the server as null, and *_cents fields as cents. */
export function useRecord(initial: Values) {
    const [values, setValues] = useState(initial);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [saving, setSaving] = useState(false);

    return {
        values,
        errors,
        saving,
        text(name: string) {
            const value = values[name];

            return typeof value === 'string' || typeof value === 'number' ? String(value) : '';
        },
        set: (name: string, value: Value) => setValues((now) => ({ ...now, [name]: value })),
        send(method: 'post' | 'put', url: string, onSuccess?: () => void) {
            setSaving(true);
            router[method](url, outgoing(values), {
                preserveScroll: true,
                onSuccess: () => {
                    setErrors({});
                    onSuccess?.();
                },
                onError: setErrors,
                onFinish: () => setSaving(false),
            });
        },
    };
}

function outgoing(values: Values): Record<string, FormDataConvertible> {
    return Object.fromEntries(
        Object.entries(values).map(([name, value]) => {
            if (name === 'tags' && typeof value === 'string') return [name, value.split(',')];
            if (value === '') return [name, null];
            if (name.endsWith('_cents') && typeof value === 'string') {
                const dollars = Number(value.replace(/[$,\s]/g, ''));

                return [name, Number.isFinite(dollars) ? Math.round(dollars * 100) : value];
            }

            return [
                name,
                Array.isArray(value) ? value.map((item) => (typeof item !== 'object' ? item : { ...item })) : value,
            ];
        }),
    );
}

export const dollars = (cents: number | null) => (cents === null ? '' : String(cents / 100));

export type RecordForm = ReturnType<typeof useRecord>;

interface FieldProps {
    form: RecordForm;
    name: string;
    label: string;
    hint?: string;
}

function Labeled({ form, name, label, hint, children }: FieldProps & { children: (id: string) => ReactNode }) {
    const id = useId();

    return (
        <div>
            <label htmlFor={id} className="mb-1 block font-semibold">
                {label}
            </label>
            {children(id)}
            {hint && <p className="mt-1 text-base text-quiet">{hint}</p>}
            {form.errors[name] && (
                <p role="alert" className="mt-1 text-alarm">
                    {form.errors[name]}
                </p>
            )}
        </div>
    );
}

export function Text({
    type = 'text',
    autoComplete = 'off',
    inputMode,
    ...props
}: FieldProps & { type?: string; autoComplete?: string; inputMode?: 'decimal' | 'numeric' }) {
    return (
        <Labeled {...props}>
            {(id) => (
                <input
                    id={id}
                    type={type}
                    inputMode={inputMode}
                    autoComplete={autoComplete}
                    className="field"
                    value={props.form.text(props.name)}
                    onChange={(event) => props.form.set(props.name, event.target.value)}
                />
            )}
        </Labeled>
    );
}

export function Area(props: FieldProps) {
    return (
        <Labeled {...props}>
            {(id) => (
                <textarea
                    id={id}
                    rows={3}
                    className="field"
                    value={props.form.text(props.name)}
                    onChange={(event) => props.form.set(props.name, event.target.value)}
                />
            )}
        </Labeled>
    );
}

export function Select({ options, ...props }: FieldProps & { options: Record<string, string> }) {
    return (
        <Labeled {...props}>
            {(id) => (
                <select
                    id={id}
                    className="field"
                    value={props.form.text(props.name)}
                    onChange={(event) => props.form.set(props.name, event.target.value)}
                >
                    {Object.entries(options).map(([value, label]) => (
                        <option key={value} value={value}>
                            {label}
                        </option>
                    ))}
                </select>
            )}
        </Labeled>
    );
}

/** Picks one of the house's own records, by ID. */
export function Pick({
    from,
    none = 'None',
    ...props
}: FieldProps & { from: 'places' | 'things' | 'people' | 'members'; none?: string }) {
    const { choices } = usePage<Shared>().props;
    const options: Choice[] = choices[from];

    return (
        <Labeled {...props}>
            {(id) => (
                <select
                    id={id}
                    className="field"
                    value={props.form.text(props.name)}
                    onChange={(event) =>
                        props.form.set(props.name, event.target.value ? Number(event.target.value) : null)
                    }
                >
                    <option value="">{none}</option>
                    {options.map((option) => (
                        <option key={option.id} value={option.id}>
                            {option.name}
                        </option>
                    ))}
                </select>
            )}
        </Labeled>
    );
}

export function Facts({ form, hint }: { form: RecordForm; hint: string }) {
    const facts = form.values.facts as Fact[];
    const change = (index: number, fact: Partial<Fact>) =>
        form.set(
            'facts',
            facts.map((old, at) => (at === index ? { ...old, ...fact } : old)),
        );

    return (
        <fieldset>
            <legend className="font-semibold">Worth looking up later</legend>
            <p className="mb-2 text-base text-quiet">{hint}</p>
            <div className="space-y-2">
                {facts.map((fact, index) => (
                    <div key={index} className="flex gap-2">
                        <input
                            aria-label="What it is"
                            placeholder="What it is"
                            className="field"
                            value={fact.label}
                            onChange={(event) => change(index, { label: event.target.value })}
                        />
                        <input
                            aria-label={fact.label || 'Answer'}
                            className="field"
                            value={fact.value}
                            onChange={(event) => change(index, { value: event.target.value })}
                        />
                        <button
                            type="button"
                            aria-label={`Remove ${fact.label}`}
                            className="px-2 text-quiet"
                            onClick={() =>
                                form.set(
                                    'facts',
                                    facts.filter((_, at) => at !== index),
                                )
                            }
                        >
                            <X size={20} />
                        </button>
                    </div>
                ))}
            </div>
            <button
                type="button"
                className="mt-1 min-h-11 font-semibold text-leaf underline"
                onClick={() => form.set('facts', [...facts, { label: '', value: '' }])}
            >
                Add a line
            </button>
        </fieldset>
    );
}

const looks = {
    primary: 'bg-ink text-paper',
    plain: 'border border-quiet',
    danger: 'text-alarm underline',
};

export function Button({
    look = 'primary',
    className = '',
    type = 'button',
    ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { look?: keyof typeof looks }) {
    return (
        <button
            type={type}
            className={`inline-flex min-h-11 items-center justify-center gap-2 rounded-md px-4 font-semibold disabled:opacity-60 ${looks[look]} ${className}`}
            {...props}
        />
    );
}

/** Asks once more before deleting, in place. */
export function DeleteButton({ url, what, onDone }: { url: string; what: string; onDone?: () => void }) {
    const [sure, setSure] = useState(false);

    return sure ? (
        <Button
            look="danger"
            onClick={() => router.delete(url, { preserveScroll: true, onSuccess: () => onDone?.() })}
            onBlur={() => setSure(false)}
        >
            Yes, delete {what}
        </Button>
    ) : (
        <Button look="danger" onClick={() => setSure(true)}>
            Delete
        </Button>
    );
}

export function Sheet({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
    const dialog = useRef<HTMLDialogElement>(null);

    useEffect(() => dialog.current?.showModal(), []);

    return (
        <dialog
            ref={dialog}
            aria-label={title}
            onClose={onClose}
            className="mt-auto mb-0 max-h-[92dvh] w-full max-w-xl overflow-y-auto rounded-t-xl bg-paper p-5 text-ink sm:m-auto sm:rounded-xl sm:p-7"
            style={{ maxWidth: 'min(36rem, 100vw)', marginInline: 'auto' }}
        >
            <div className="mb-4 flex items-start justify-between gap-4">
                <h2 className="text-2xl leading-tight font-bold">{title}</h2>
                <button type="button" aria-label="Close" className="-m-2 p-3" onClick={() => dialog.current?.close()}>
                    <X />
                </button>
            </div>
            {children}
        </dialog>
    );
}

/** A record's form in a sheet: fields, a save button, and delete when there's something to delete. */
export function RecordSheet({
    title,
    form,
    method,
    url,
    save = 'Save',
    remove,
    onClose,
    children,
}: {
    title: string;
    form: RecordForm;
    method: 'post' | 'put';
    url: string;
    save?: string;
    remove?: string;
    onClose: () => void;
    children: ReactNode;
}) {
    return (
        <Sheet title={title} onClose={onClose}>
            <form
                className="space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send(method, url, onClose);
                }}
            >
                {children}
                <div className="flex items-center justify-between pt-2 pb-[env(safe-area-inset-bottom)]">
                    <Button type="submit" disabled={form.saving}>
                        {save}
                    </Button>
                    {remove && <DeleteButton url={url} what={remove} onDone={onClose} />}
                </div>
            </form>
        </Sheet>
    );
}

export function Tick({ label, on, toggle }: { label: string; on: boolean; toggle: () => void }) {
    return (
        <label className="flex min-h-11 items-center gap-3">
            <input type="checkbox" className="size-6 shrink-0 accent-leaf" checked={on} onChange={toggle} />
            {label}
        </label>
    );
}

/** An address to copy. */
export function CopyBox({ text }: { text: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <div className="flex gap-2">
            <input
                readOnly
                aria-label="Text to copy"
                className="field"
                value={text}
                onFocus={(event) => event.target.select()}
            />
            {/* Browsers only let a page copy over HTTPS. */}
            {window.isSecureContext && (
                <Button
                    look="plain"
                    onClick={() => void navigator.clipboard.writeText(text).then(() => setCopied(true))}
                >
                    {copied ? 'Copied' : 'Copy'}
                </Button>
            )}
        </div>
    );
}
