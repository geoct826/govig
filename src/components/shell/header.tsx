import { domainHeaders, type DomainHeader, type HeaderPlace } from "@/domain-mounts"

const headers = Object.entries(domainHeaders)

function headersAt(place: HeaderPlace) {
  const direction = place === "right" ? -1 : 1
  return headers
    .filter(([, mod]) => mod.place === place)
    .sort(
      ([aPath, a], [bPath, b]) =>
        direction * (a.order - b.order) || aPath.localeCompare(bPath)
    )
}

function HeaderItems({ items }: { items: [string, DomainHeader][] }) {
  return items.map(([path, mod]) => {
    const Header = mod.Header
    return <Header key={path} />
  })
}

export function ShellHeader({ adminArea = false }: { adminArea?: boolean }) {
  return (
    <header className="relative flex h-14 shrink-0 items-center border-b border-plan/35 px-4">
      <a
        href={adminArea ? "/admin" : "/"}
        className="font-heading text-lg font-semibold tracking-tight text-foreground"
      >
        {adminArea ? "Admin" : "Govig"}
      </a>
      <div className="absolute left-1/2 flex -translate-x-1/2 items-center gap-2">
        <HeaderItems items={headersAt("middle")} />
      </div>
      <div className="ml-auto flex items-center gap-2">
        <HeaderItems items={headersAt("right")} />
      </div>
    </header>
  )
}
