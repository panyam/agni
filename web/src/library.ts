// Entry point for the store's pages (agni issues 1719, 1697). /designs/ lists the designs a server
// holds and /designs/<id> shows one, /projects/ and /projects/<id> the projects, and /packs/ and
// /packs/<id> the packs, and /series/<id> one series (agni issue 2442). The server serves one shell for
// all of them, and this reads which from the URL.

import { BaseComponent, EventBus, LifecycleController, type LCMComponent } from "@panyam/tsappkit";
import { designIsland, libraryIsland } from "./librarypanels.jsx";
import { keptListIsland, LIBRARIES, projectIsland, projectsIsland, RULE_SETS } from "./storepanels.jsx";
import { seriesIsland } from "./seriespanels.jsx";
import { libraryPageIsland } from "./librarypage.jsx";
import { ruleSetPageIsland } from "./rulesetpage.jsx";
import { storeRoute } from "./storepages.js";
import { brandName } from "./brand.js";

class LibraryRoot extends BaseComponent {
  override performLocalInit(): LCMComponent[] {
    const el = document.getElementById("library");
    if (!el) return [];
    const route = storeRoute(window.location.pathname);
    switch (route.kind) {
      case "design":
        document.title = `${route.id} — ${brandName()} designs`;
        return [designIsland(el, this._eventBus, route.id)];
      case "projects":
        document.title = `${brandName()} projects`;
        return [projectsIsland(el, this._eventBus)];
      case "project":
        document.title = `${route.id} — ${brandName()} projects`;
        return [projectIsland(el, this._eventBus, route.id)];
      case "libraries":
        document.title = `${brandName()} libraries`;
        return [keptListIsland(el, this._eventBus, LIBRARIES)];
      case "rulesets":
        document.title = `${brandName()} rule sets`;
        return [keptListIsland(el, this._eventBus, RULE_SETS)];
      case "series":
        document.title = `${route.id} — ${brandName()} series`;
        return [seriesIsland(el, this._eventBus, route.id)];
      case "library":
        document.title = `${route.id} — ${brandName()} libraries`;
        return [libraryPageIsland(el, this._eventBus, route.id, route.section)];
      case "ruleset":
        document.title = `${route.id} — ${brandName()} rule sets`;
        return [ruleSetPageIsland(el, this._eventBus, route.id, route.section)];
      default:
        return [libraryIsland(el, this._eventBus)];
    }
  }
}

const bus = new EventBus();
const controller = new LifecycleController(bus);
void controller.initializeFromRoot(new LibraryRoot("app", document.body, bus)).catch((err) => {
  console.error(err);
});
