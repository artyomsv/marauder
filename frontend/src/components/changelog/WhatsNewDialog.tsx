import { useEffect, useRef, useState } from "react";
import { Link, useMatch } from "react-router-dom";
import * as Dialog from "@radix-ui/react-dialog";
import { X } from "lucide-react";

import { useT } from "@/i18n";
import { EntryGroups } from "@/components/changelog/EntryGroups";
import { Button } from "@/components/ui/button";
import { decideWhatsNew, type WhatsNewDecision } from "@/lib/changelog/whats-new";
import {
  useChangelogReleases,
  useChangelogSeen,
  useMarkChangelogSeen,
} from "@/lib/hooks/useChangelog";

const MAX_PER_GROUP = 8;

type Shown = Extract<WhatsNewDecision, { kind: "show" }>;

/**
 * What changed since the release this user last saw, shown once after an
 * upgrade. The decision is taken once per page load, when the bundled releases
 * and the stored marker are both known; while the marker cannot be read,
 * nothing is shown and nothing is written.
 *
 * Every way to close it records the newest release as seen; for "All changes"
 * the changelog page does that. A press outside
 * does not close it, so a stray click cannot spend the one showing.
 */
export function WhatsNewDialog() {
  const t = useT();
  const onChangelogPage = useMatch("/changelog") !== null;
  const { data: releases } = useChangelogReleases();
  const { data: marker } = useChangelogSeen();
  const markSeen = useMarkChangelogSeen();
  const [shown, setShown] = useState<Shown | null>(null);
  const decided = useRef(false);
  const gotIt = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (decided.current || !releases || !marker) return;
    decided.current = true;
    // The changelog page shows the same news and records it as seen itself.
    if (onChangelogPage) return;
    const decision = decideWhatsNew({ seen: marker.version, releases });
    if (decision.kind === "mark") void markSeen(decision.version);
    if (decision.kind === "show") setShown(decision);
  }, [releases, marker, onChangelogPage, markSeen]);

  if (!shown) return null;

  const close = () => {
    setShown(null);
    void markSeen(shown.version);
  };
  const count = shown.releases.length;

  return (
    <Dialog.Root open onOpenChange={(isOpen) => !isOpen && close()}>
      <Dialog.Portal>
        <Dialog.Overlay
          data-testid="whats-new-backdrop"
          className="fixed inset-0 z-40 bg-background/60 backdrop-blur-sm"
        />
        <Dialog.Content
          onInteractOutside={(e) => e.preventDefault()}
          onOpenAutoFocus={(e) => {
            e.preventDefault();
            gotIt.current?.focus();
          }}
          className="fixed left-1/2 top-1/2 z-50 flex max-h-[85vh] w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 flex-col rounded-xl border border-border/60 bg-background shadow-2xl focus:outline-none"
        >
          <div className="flex shrink-0 items-start justify-between gap-4 border-b border-border/60 p-5">
            <div>
              <Dialog.Title className="text-lg font-semibold tracking-tight">
                {t("changelog.whatsNew")}
              </Dialog.Title>
              <Dialog.Description className="mt-1 font-mono text-xs text-muted-foreground">
                {shown.from} → {shown.version} ·{" "}
                {t(count === 1 ? "changelog.releases.one" : "changelog.releases.other", { count })}
              </Dialog.Description>
            </div>
            <Dialog.Close asChild>
              <button
                type="button"
                aria-label={t("changelog.close")}
                className="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-muted/40 hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <X className="size-4" />
              </button>
            </Dialog.Close>
          </div>
          <div className="overflow-y-auto p-5">
            <EntryGroups releases={shown.releases} maxPerGroup={MAX_PER_GROUP} />
          </div>
          <div className="flex shrink-0 items-center justify-end gap-3 border-t border-border/60 p-4">
            <Button asChild variant="ghost">
              {/* The page records the release as seen itself. */}
              <Link to="/changelog" onClick={() => setShown(null)}>
                {t("changelog.allChanges")}
              </Link>
            </Button>
            <Button ref={gotIt} onClick={close}>
              {t("changelog.gotIt")}
            </Button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
