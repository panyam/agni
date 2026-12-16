// The store's shared page pieces (agni issues 2646, 2651). An entity's page shows read-only tables,
// and every New and Edit opens an EntityModal over it, as NewDesignDialog does for a design. Remove
// asks through ConfirmRemove. EntityPage lays out the heading, the store's nav and a menu of the
// entity's sections. Once a second entity uses them they move to tsappkit-solid.

import type { StoreSpace } from "./keptkinds.js";
import { createSignal, For, onCleanup, Show, type JSX } from "solid-js";
import { explain, StoreNav } from "./librarypanels.jsx";

// EntityModal is a dialog over the page. Escape, Cancel or a click on the backdrop closes it. Save
// runs onSave, and the dialog stays open showing the error when onSave throws or returns one, so the
// person can fix the form. saveOff, when set, turns Save off and is its tooltip.
export function EntityModal(props: {
  title: string;
  testid: string;
  saveLabel?: string;
  saveOff?: string;
  onClose: () => void;
  onSave: () => Promise<string | void>;
  children: JSX.Element;
}) {
  const [error, setError] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const onKey = (e: KeyboardEvent) => {
    if (e.key === "Escape") props.onClose();
  };
  document.addEventListener("keydown", onKey);
  onCleanup(() => document.removeEventListener("keydown", onKey));
  const save = async () => {
    setBusy(true);
    setError("");
    try {
      const err = await props.onSave();
      if (err) setError(err);
      else props.onClose();
    } catch (e) {
      setError(explain(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <div
      class="lb-backdrop"
      data-testid={`${props.testid}-backdrop`}
      onClick={(e) => {
        if (e.target === e.currentTarget) props.onClose();
      }}
    >
      <form
        class="lb-dialog lb-entity-form"
        role="dialog"
        aria-modal="true"
        aria-label={props.title}
        data-testid={props.testid}
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        <h2 class="lb-title">{props.title}</h2>
        {props.children}
        <p class="lb-status lb-error" data-testid={`${props.testid}-error`}>
          {error()}
        </p>
        <p class="lb-dialog-actions">
          <button type="button" class="lb-btn" data-action="cancel" onClick={() => props.onClose()}>
            Cancel
          </button>
          <button type="submit" class="lb-btn lb-view" data-action="save" disabled={busy() || !!props.saveOff} title={props.saveOff ?? ""}>
            {props.saveLabel ?? "Save to draft"}
          </button>
        </p>
      </form>
    </div>
  );
}

// ConfirmRemove asks before a remove. what names the thing removed, and note says where the remove
// goes, such as "into the draft".
export function ConfirmRemove(props: { what: string; note?: string; onClose: () => void; onRemove: () => Promise<string | void> }) {
  return (
    <EntityModal title={`Remove ${props.what}?`} testid="confirm-remove" saveLabel="Remove" onClose={props.onClose} onSave={props.onRemove}>
      <Show when={props.note}>
        <p class="lb-note">{props.note}</p>
      </Show>
    </EntityModal>
  );
}

// EntityPage is one entity's page: the store's nav, a trail back to its list, its title and meta
// line, a menu of its sections, a bar under the menu, and the section's content.
export function EntityPage(props: {
  here: StoreSpace;
  trail: { label: string; href: string };
  title: string;
  meta?: JSX.Element;
  actions?: JSX.Element;
  sections: { id: string; label: string; href: string; badge?: string }[];
  current: string;
  bar?: JSX.Element;
  children: JSX.Element;
}) {
  return (
    <div class="lb-design lb-entity" data-testid="entity-page">
      <StoreNav here={props.here} />
      <p class="lb-meta">
        <a href={props.trail.href}>{props.trail.label}</a> /
      </p>
      <div class="lb-head">
        <h2 class="lb-title">{props.title}</h2>
        <span class="lb-entity-actions">{props.actions}</span>
      </div>
      <Show when={props.meta}>
        <p class="lb-meta">{props.meta}</p>
      </Show>
      <nav class="lb-tabs" data-testid="entity-sections">
        <For each={props.sections}>
          {(s) => (
            <a class="lb-tab" classList={{ "lb-tab-on": s.id === props.current }} href={s.href} data-section={s.id} aria-current={s.id === props.current ? "page" : undefined}>
              {s.label}
              <Show when={s.badge}>
                <span class="lb-badge">{s.badge}</span>
              </Show>
            </a>
          )}
        </For>
      </nav>
      {props.bar}
      <section data-testid={`section-${props.current}`}>{props.children}</section>
    </div>
  );
}

// SectionHead is a section's heading, what it does, and its one New or Edit action.
export function SectionHead(props: { title: string; about: string; action: string; testid: string; off: string; onAction: () => void }) {
  return (
    <div class="lb-section-head">
      <div>
        <h2 class="lb-title">{props.title}</h2>
        <p class="lb-note">{props.about}</p>
      </div>
      <button type="button" class="lb-btn lb-view" data-action={props.testid} disabled={!!props.off} title={props.off} onClick={() => props.onAction()}>
        {props.action}
      </button>
    </div>
  );
}
