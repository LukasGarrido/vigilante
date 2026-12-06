// Una sección anunciada que todavía no hace nada.
export default function ComingSoon({ title, children }: { title: string; children: string }) {
    return (
        <>
            <header className="border-b-2 border-ink pb-3">
                <h1 className="title-enter font-display text-3xl leading-none font-bold md:text-4xl">{title}</h1>
            </header>
            <div className="rounded-lg border border-dashed border-field bg-surface p-8 text-center">
                <p className="font-display text-xl font-bold">Próximamente</p>
                <p className="mx-auto mt-2 max-w-md text-ink-2">{children}</p>
            </div>
        </>
    );
}
