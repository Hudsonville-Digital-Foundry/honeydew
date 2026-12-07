export interface Fact {
    label: string;
    value: string;
}

export interface House {
    id: number;
    name: string;
    address: string | null;
    year_built: number | null;
    moved_in_on: string | null;
    timezone: string;
}

export interface Place {
    id: number;
    name: string;
    floor: string;
    facts: Fact[];
    notes: string | null;
}

export interface Thing {
    id: number;
    place_id: number | null;
    name: string;
    maker: string | null;
    model: string | null;
    serial: string | null;
    installed_on: string | null;
    warranty_until: string | null;
    retired_on: string | null;
    facts: Fact[];
    notes: string | null;
    place?: Place | null;
}

export interface Person {
    id: number;
    name: string;
    trade: string | null;
    company: string | null;
    phone: string | null;
    email: string | null;
    notes: string | null;
}

export interface Upkeep {
    id: number;
    thing_id: number | null;
    place_id: number | null;
    name: string;
    how: string | null;
    every: number;
    unit: string;
    month: number | null;
    from_month: number | null;
    to_month: number | null;
    due_on: string;
    last_done_on: string | null;
    thing?: Thing | null;
    place?: Place | null;
}

export interface Step {
    id: number;
    name: string;
    done: boolean;
}

export interface Job {
    id: number;
    thing_id: number | null;
    place_id: number | null;
    person_id: number | null;
    user_id: number | null;
    name: string;
    notes: string | null;
    stage: 'todo' | 'waiting' | 'doing' | 'done';
    waiting_on: string | null;
    due_on: string | null;
    finished_on: string | null;
    budget_cents: number | null;
    tags: string[];
    thing?: Thing | null;
    place?: Place | null;
    person?: Person | null;
    user?: { id: number; name: string } | null;
    steps?: Step[];
}

export interface Paper {
    id: number;
    name: string;
    kind: string;
    mime: string;
    size: number;
    thing?: Thing | null;
    place?: Place | null;
}

export interface Entry {
    id: number;
    kind: string;
    happened_on: string;
    title: string;
    body: string | null;
    cost_cents: number | null;
    thing_id: number | null;
    place_id: number | null;
    job_id: number | null;
    person_id: number | null;
    recorded_by: string | null;
    thing?: Thing | null;
    place?: Place | null;
    person?: Person | null;
    papers?: Paper[];
}

export interface PlanItem {
    id: string;
    kind: 'wall' | 'door' | 'window' | 'box' | 'line' | 'note';
    x: number;
    y: number;
    x2: number;
    y2: number;
    w: number;
    h: number;
    angle: number;
    label: string;
}

export interface Plan {
    id: number;
    name: string;
    place_id: number | null;
    job_id: number | null;
    items: PlanItem[];
    backdrop_id: number | null;
    backdrop_width: number;
    version: number;
    place?: Place | null;
    job?: Job | null;
}

export interface Choice {
    id: number;
    name: string;
    place_id?: number;
}

export interface Shared {
    user: { id: number; name: string; owner: boolean };
    house: House;
    today: string;
    choices: {
        places: Choice[];
        things: Choice[];
        people: Choice[];
        members: Choice[];
        houses: Choice[];
        catalog: { name: string; items: string[] }[];
    };
    [key: string]: unknown;
}
