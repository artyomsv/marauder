import { useEffect, useRef } from "react";

import { useT } from "@/i18n";
import { EntryGroups } from "@/components/changelog/EntryGroups";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useChangelogReleases, useMarkChangelogSeen } from "@/lib/hooks/useChangelog";

const GITHUB_RELEASES = "https://github.com/artyomsv/marauder/releases";

/** Every release recorded in this build, newest first. Opening it counts as having seen it. */
export function ChangelogPage() {
  const t = useT();
  const { data: releases, isError } = useChangelogReleases();
  const markSeen = useMarkChangelogSeen();
  const reported = useRef(false);
  const newest = releases?.[0]?.version;

  useEffect(() => {
    if (!newest || reported.current) return;
    reported.current = true;
    void markSeen(newest);
  }, [newest, markSeen]);

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-3xl font-semibold tracking-tight">{t("changelog.title")}</h1>
        <p className="mt-2 text-sm text-muted-foreground">{t("changelog.blurb")}</p>
      </header>

      {isError && <p className="text-sm text-destructive">{t("changelog.loadError")}</p>}
      {releases?.length === 0 && (
        <p className="text-sm text-muted-foreground">{t("changelog.empty")}</p>
      )}

      {releases?.map((release) => (
        <Card key={release.version} role="article" aria-label={release.version}>
          <CardHeader className="flex-row items-baseline justify-between space-y-0">
            <CardTitle>
              <h2 className="font-mono">{release.version}</h2>
            </CardTitle>
            <time dateTime={release.date} className="font-mono text-xs text-muted-foreground">
              {release.date}
            </time>
          </CardHeader>
          <CardContent>
            {release.entries.length === 0 ? (
              <p className="text-sm text-muted-foreground">{t("changelog.noChanges")}</p>
            ) : (
              <EntryGroups releases={[release]} showRefs />
            )}
          </CardContent>
        </Card>
      ))}

      <a
        href={GITHUB_RELEASES}
        target="_blank"
        rel="noreferrer"
        className="inline-block text-sm text-primary underline-offset-4 hover:underline"
      >
        {t("changelog.older")}
      </a>
    </div>
  );
}
