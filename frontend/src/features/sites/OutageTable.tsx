import type { Outage } from './api';
import { dateTime, reason, span } from './format';

export default function OutageTable({ outages, now }: { outages: Outage[]; now: number }) {
    return (
        <section>
            <h3 className="text-[15px] font-bold">Últimas caídas</h3>
            {outages.length === 0 ? (
                <p className="text-ink-2">Sin caídas registradas.</p>
            ) : (
                <div className="overflow-x-auto">
                    <table className="w-full text-left tabular-nums">
                        <thead>
                            <tr className="border-b-2 border-ink text-xs tracking-wide text-ink-2 uppercase">
                                <th className="p-2">Inicio</th>
                                <th className="p-2">Motivo</th>
                                <th className="p-2">Duración</th>
                            </tr>
                        </thead>
                        <tbody>
                            {outages.map((outage) => (
                                <tr key={outage.id} className="border-b border-hair transition-colors last:border-0 hover:bg-sunk/55">
                                    <td className="p-2">{dateTime(outage.started_at)}</td>
                                    <td className="p-2">{reason(outage.reason)}</td>
                                    <td className="p-2">
                                        {outage.resolved_at
                                            ? span(Date.parse(outage.resolved_at) - Date.parse(outage.started_at))
                                            : `En curso (${span(now - Date.parse(outage.started_at))})`}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}
