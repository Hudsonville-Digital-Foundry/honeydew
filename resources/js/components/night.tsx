import { Link } from '@inertiajs/react';

export interface Room {
    id: number;
    name: string;
    floor: string;
    due: number;
}

/** The house in cross-section, drawn from its own rooms. A light is on wherever something's due. */
export function NightHouse({ rooms }: { rooms: Room[] }) {
    const on = (floor: string) => rooms.filter((room) => room.floor === floor);
    const storeys = ['third', 'second', 'main'].filter((floor) => on(floor).length > 0);

    return (
        <nav aria-label="Rooms" className="night -mx-4 sm:mx-0 sm:rounded-xl">
            <div className="moon" aria-hidden />
            <div className="house">
                <div>
                    <div className="roof">
                        <div>
                            {on('attic').map((room) => (
                                <RoomLink key={room.id} room={room} />
                            ))}
                        </div>
                    </div>
                    {storeys.map((floor) => (
                        <Floor key={floor} rooms={on(floor)} />
                    ))}
                </div>
                <div className="ground">
                    {on('outside').map((room) => (
                        <RoomLink key={room.id} room={room} className="" />
                    ))}
                </div>
                <div className="below">{on('basement').length > 0 && <Floor rooms={on('basement')} />}</div>
            </div>
        </nav>
    );
}

function Floor({ rooms }: { rooms: Room[] }) {
    return (
        <div className="floor">
            {rooms.map((room) => (
                <RoomLink key={room.id} room={room} />
            ))}
        </div>
    );
}

function RoomLink({ room, className = 'room' }: { room: Room; className?: string }) {
    return (
        <Link href={`/rooms/${room.id}`} className={className} data-lit={room.due > 0}>
            <span>
                {room.name}
                {room.due > 0 && <span className="sr-only">, {room.due} due</span>}
            </span>
        </Link>
    );
}
