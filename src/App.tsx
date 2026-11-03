import { ProductShell } from "@/components/shell/product-shell"
import { domainMounts } from "@/domain-mounts"

const dialogs = Object.entries(domainMounts).flatMap(([path, mount]) =>
  mount.Dialog ? [{ path, Dialog: mount.Dialog }] : []
)

export function App() {
  return (
    <>
      <ProductShell />
      {dialogs.map(({ path, Dialog }) => (
        <Dialog key={path} />
      ))}
    </>
  )
}

export default App
