import { BuildingPage } from "./building"
import { ConceptsPage } from "./concepts"
import { GetStartedPage } from "./get-started"
import { HostingPage } from "./hosting"
import { OperatePage } from "./operate"
import { HomePage } from "./page"
import { ReferencePage } from "./reference"

export const pages = [
  { path: "/", label: "Govig", order: 0, Page: HomePage },
  { path: "/get-started", label: "Get started", order: 10, Page: GetStartedPage },
  { path: "/hosting", label: "Hosting", order: 20, Page: HostingPage },
  { path: "/concepts", label: "Concepts", order: 40, Page: ConceptsPage },
  { path: "/building", label: "Building", order: 50, Page: BuildingPage },
  { path: "/reference", label: "Reference", order: 70, Page: ReferencePage },
  { path: "/operate", label: "Operate", order: 80, Page: OperatePage },
]
